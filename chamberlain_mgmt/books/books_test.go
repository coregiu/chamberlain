package books

import (
	"chamberlain_mgmt/config"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func setupBookTest(t *testing.T) (string, func()) {
	rootPath, err := ioutil.TempDir("", "chamberlain-books-test")
	if err != nil {
		t.Fatal(err)
	}
	bookConfig := config.GetBookConfig()
	originalConfig := *bookConfig
	bookConfig.RootPath = rootPath
	bookConfig.PhilosophyDir = "哲学"
	bookConfig.TechnologyDir = "技术"

	if err := os.MkdirAll(filepath.Join(rootPath, "哲学"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rootPath, "技术", "子目录"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(rootPath, "技术", "机器人导论.pdf"), []byte("%PDF-test"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(rootPath, "技术", "子目录", "笔记.md"), []byte("# note"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(rootPath, "技术", "说明.txt"), []byte("text"), 0644); err != nil {
		t.Fatal(err)
	}
	return rootPath, func() {
		*bookConfig = originalConfig
		_ = os.RemoveAll(rootPath)
	}
}

func TestListRootSortsDirectoriesFirst(t *testing.T) {
	_, cleanup := setupBookTest(t)
	defer cleanup()

	listing, err := List("technology", "")
	if err != nil {
		t.Fatal(err)
	}
	if listing.CategoryName != "技术总结" || listing.Directory != "技术" || listing.Path != "" {
		t.Fatalf("unexpected listing metadata: %+v", listing)
	}
	if len(listing.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(listing.Entries))
	}
	if !listing.Entries[0].IsDir || listing.Entries[0].Name != "子目录" {
		t.Fatalf("expected directory first, got %+v", listing.Entries[0])
	}
	expectedNames := []string{"子目录", "机器人导论.pdf", "说明.txt"}
	for index, entry := range listing.Entries {
		if entry.Name != expectedNames[index] {
			t.Fatalf("expected entry %d to be %s, got %s", index, expectedNames[index], entry.Name)
		}
	}
	if listing.Entries[1].PreviewType != "pdf" || listing.Entries[1].Size != int64(len("%PDF-test")) {
		t.Fatalf("unexpected pdf entry: %+v", listing.Entries[1])
	}
	for _, breadcrumb := range listing.Breadcrumbs {
		if breadcrumb.Name == "技术" {
			t.Fatalf("unexpected extra breadcrumb root: %+v", listing.Breadcrumbs)
		}
	}
}

func TestListSubDirectoryAndBreadcrumbs(t *testing.T) {
	_, cleanup := setupBookTest(t)
	defer cleanup()

	listing, err := List("technology", "子目录")
	if err != nil {
		t.Fatal(err)
	}
	if listing.Path != "子目录" || len(listing.Entries) != 1 || listing.Entries[0].Name != "笔记.md" {
		t.Fatalf("unexpected sub directory listing: %+v", listing)
	}
	if listing.Entries[0].PreviewType != "text" {
		t.Fatalf("expected markdown preview type text, got %s", listing.Entries[0].PreviewType)
	}
	if len(listing.Breadcrumbs) != 2 || listing.Breadcrumbs[0].Name != "技术总结" || listing.Breadcrumbs[1].Path != "子目录" {
		t.Fatalf("unexpected breadcrumbs: %+v", listing.Breadcrumbs)
	}
}

func TestListEmptyCategoryDirectory(t *testing.T) {
	_, cleanup := setupBookTest(t)
	defer cleanup()

	listing, err := List("philosophy", "")
	if err != nil {
		t.Fatal(err)
	}
	if listing.CategoryName != "人生哲学" || len(listing.Entries) != 0 {
		t.Fatalf("unexpected empty category listing: %+v", listing)
	}
}

func TestRejectPathTraversalAndUnknownCategory(t *testing.T) {
	_, cleanup := setupBookTest(t)
	defer cleanup()

	invalidPaths := []string{"../哲学", "..", "/etc/passwd", "子目录/../../技术"}
	for _, invalidPath := range invalidPaths {
		if _, err := List("technology", invalidPath); err != ErrInvalidPath {
			t.Fatalf("expected invalid path error for %s, got %v", invalidPath, err)
		}
	}
	if _, err := List("unknown", ""); err != ErrUnknownCategory {
		t.Fatalf("expected unknown category error, got %v", err)
	}
	if _, err := List("technology", "not-exist"); err != ErrNotFound {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestResolveFile(t *testing.T) {
	rootPath, cleanup := setupBookTest(t)
	defer cleanup()

	filePath, err := ResolveFile("technology", "子目录/笔记.md")
	if err != nil {
		t.Fatal(err)
	}
	expectedPath, _ := filepath.EvalSymlinks(filepath.Join(rootPath, "技术", "子目录", "笔记.md"))
	if filePath != expectedPath {
		t.Fatalf("expected %s, got %s", expectedPath, filePath)
	}
	if _, err := ResolveFile("technology", "子目录"); err != ErrNotFile {
		t.Fatalf("expected not file error, got %v", err)
	}
	if _, err := ResolveFile("technology", "../技术/机器人导论.pdf"); err != ErrInvalidPath {
		t.Fatalf("expected invalid path error, got %v", err)
	}
}

func TestRejectSymlinkEscape(t *testing.T) {
	rootPath, cleanup := setupBookTest(t)
	defer cleanup()

	outsidePath, err := ioutil.TempDir("", "chamberlain-books-outside")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(outsidePath)
	if err := ioutil.WriteFile(filepath.Join(outsidePath, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(rootPath, "技术", "escape")
	if err := os.Symlink(outsidePath, linkPath); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if _, err := ResolveFile("technology", "escape/secret.txt"); err != ErrInvalidPath {
		t.Fatalf("expected invalid path error for symlink escape, got %v", err)
	}
}

func TestGetCategoriesAvailability(t *testing.T) {
	rootPath, cleanup := setupBookTest(t)
	defer cleanup()

	categories := GetCategories()
	if len(categories) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(categories))
	}
	for _, category := range categories {
		if !category.Available {
			t.Fatalf("expected category %s available", category.Key)
		}
	}
	if err := os.RemoveAll(filepath.Join(rootPath, "哲学")); err != nil {
		t.Fatal(err)
	}
	for _, category := range GetCategories() {
		if category.Key == "philosophy" && category.Available {
			t.Fatal("expected removed philosophy directory to be unavailable")
		}
	}
}
