package books

import (
	"chamberlain_mgmt/config"
	"errors"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrUnknownCategory = errors.New("unknown book category")
	ErrInvalidPath     = errors.New("invalid book path")
	ErrNotFound        = errors.New("book path not found")
	ErrNotFile         = errors.New("book target is not a file")
)

type (
	Category struct {
		Key       string `json:"key"`
		Name      string `json:"name"`
		Directory string `json:"directory"`
		Available bool   `json:"available"`
	}
	Breadcrumb struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	Entry struct {
		Name        string `json:"name"`
		Path        string `json:"path"`
		IsDir       bool   `json:"isDir"`
		Size        int64  `json:"size"`
		ModTime     string `json:"modTime"`
		Extension   string `json:"extension"`
		PreviewType string `json:"previewType"`
	}
	Listing struct {
		Category     string       `json:"category"`
		CategoryName string       `json:"categoryName"`
		Directory    string       `json:"directory"`
		Path         string       `json:"path"`
		Breadcrumbs  []Breadcrumb `json:"breadcrumbs"`
		Entries      []Entry      `json:"entries"`
	}
	categoryDef struct {
		Key       string
		Name      string
		Directory string
		RootPath  string
	}
)

const (
	fallbackBooksRoot     = "/mnt/d/Books"
	fallbackPhilosophyDir = "哲学"
	fallbackTechnologyDir = "技术"
)

func getCategoryDefinitions() []categoryDef {
	rootPath := fallbackBooksRoot
	philosophyDir := fallbackPhilosophyDir
	technologyDir := fallbackTechnologyDir
	if bookConfig := config.GetBookConfig(); bookConfig != nil {
		if strings.TrimSpace(bookConfig.RootPath) != "" {
			rootPath = bookConfig.RootPath
		}
		if strings.TrimSpace(bookConfig.PhilosophyDir) != "" {
			philosophyDir = bookConfig.PhilosophyDir
		}
		if strings.TrimSpace(bookConfig.TechnologyDir) != "" {
			technologyDir = bookConfig.TechnologyDir
		}
	}
	return []categoryDef{
		{Key: "philosophy", Name: "人生哲学", Directory: philosophyDir, RootPath: rootPath},
		{Key: "technology", Name: "技术总结", Directory: technologyDir, RootPath: rootPath},
	}
}

func findCategory(categoryKey string) (categoryDef, error) {
	for _, definition := range getCategoryDefinitions() {
		if definition.Key == categoryKey {
			return definition, nil
		}
	}
	return categoryDef{}, ErrUnknownCategory
}

func GetCategories() []Category {
	categories := make([]Category, 0)
	for _, definition := range getCategoryDefinitions() {
		_, _, _, err := resolveTarget(definition, "")
		categories = append(categories, Category{
			Key:       definition.Key,
			Name:      definition.Name,
			Directory: definition.Directory,
			Available: err == nil,
		})
	}
	return categories
}

func List(categoryKey string, relativePath string) (*Listing, error) {
	definition, err := findCategory(categoryKey)
	if err != nil {
		return nil, err
	}
	_, targetPath, cleanPath, err := resolveTarget(definition, relativePath)
	if err != nil {
		return nil, err
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !targetInfo.IsDir() {
		return nil, ErrNotFound
	}

	dirEntries, err := ioutil.ReadDir(targetPath)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(dirEntries))
	for _, dirEntry := range dirEntries {
		name := dirEntry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		isDir := dirEntry.IsDir()
		if dirEntry.Mode()&os.ModeSymlink != 0 {
			if linkedInfo, statErr := os.Stat(filepath.Join(targetPath, name)); statErr == nil {
				isDir = linkedInfo.IsDir()
			}
		}
		entryPath := name
		if cleanPath != "" {
			entryPath = cleanPath + "/" + name
		}
		extension := ""
		if !isDir {
			extension = strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
		}
		entry := Entry{
			Name:        name,
			Path:        entryPath,
			IsDir:       isDir,
			Size:        dirEntry.Size(),
			ModTime:     dirEntry.ModTime().Format(time.RFC3339),
			Extension:   extension,
			PreviewType: previewTypeForExtension(extension),
		}
		if isDir {
			entry.Size = 0
		}
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		leftName := strings.ToLower(entries[i].Name)
		rightName := strings.ToLower(entries[j].Name)
		if leftName == rightName {
			return entries[i].Name < entries[j].Name
		}
		return leftName < rightName
	})

	return &Listing{
		Category:     definition.Key,
		CategoryName: definition.Name,
		Directory:    definition.Directory,
		Path:         cleanPath,
		Breadcrumbs:  buildBreadcrumbs(definition.Name, cleanPath),
		Entries:      entries,
	}, nil
}

func ResolveFile(categoryKey string, relativePath string) (string, error) {
	definition, err := findCategory(categoryKey)
	if err != nil {
		return "", err
	}
	_, targetPath, cleanPath, err := resolveTarget(definition, relativePath)
	if err != nil {
		return "", err
	}
	if cleanPath == "" {
		return "", ErrNotFile
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", err
	}
	if targetInfo.IsDir() || !targetInfo.Mode().IsRegular() {
		return "", ErrNotFile
	}
	return targetPath, nil
}

func resolveTarget(definition categoryDef, relativePath string) (string, string, string, error) {
	cleanPath, err := cleanRelativePath(relativePath)
	if err != nil {
		return "", "", "", err
	}
	rootAbs, err := filepath.Abs(definition.RootPath)
	if err != nil {
		return "", "", "", err
	}
	cleanDirectory, err := cleanRelativePath(strings.Trim(strings.ReplaceAll(definition.Directory, "\\", "/"), "/"))
	if err != nil || cleanDirectory == "" {
		return "", "", "", ErrInvalidPath
	}
	baseAbs := filepath.Join(rootAbs, filepath.FromSlash(cleanDirectory))
	basePath, err := filepath.EvalSymlinks(baseAbs)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", err
	}
	baseInfo, err := os.Stat(basePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", err
	}
	if !baseInfo.IsDir() {
		return "", "", "", ErrNotFound
	}

	candidatePath := filepath.Join(basePath, filepath.FromSlash(cleanPath))
	if !isSubPath(basePath, candidatePath) {
		return "", "", "", ErrInvalidPath
	}
	resolvedPath, err := filepath.EvalSymlinks(candidatePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", err
	}
	if !isSubPath(basePath, resolvedPath) {
		return "", "", "", ErrInvalidPath
	}
	return basePath, resolvedPath, cleanPath, nil
}

func cleanRelativePath(rawPath string) (string, error) {
	if strings.IndexByte(rawPath, 0) >= 0 {
		return "", ErrInvalidPath
	}
	if rawPath == "" {
		return "", nil
	}
	normalized := strings.ReplaceAll(rawPath, "\\", "/")
	if strings.HasPrefix(normalized, "/") {
		return "", ErrInvalidPath
	}
	cleaned := path.Clean(normalized)
	if cleaned == "." {
		return "", nil
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", ErrInvalidPath
	}
	for _, segment := range strings.Split(cleaned, "/") {
		if segment == ".." {
			return "", ErrInvalidPath
		}
	}
	return cleaned, nil
}

func isSubPath(basePath string, targetPath string) bool {
	relative, err := filepath.Rel(basePath, targetPath)
	if err != nil {
		return false
	}
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)))
}

func buildBreadcrumbs(categoryName string, cleanPath string) []Breadcrumb {
	breadcrumbs := []Breadcrumb{{Name: categoryName, Path: ""}}
	if cleanPath == "" {
		return breadcrumbs
	}
	accumulated := ""
	for _, segment := range strings.Split(cleanPath, "/") {
		if segment == "" {
			continue
		}
		if accumulated == "" {
			accumulated = segment
		} else {
			accumulated = accumulated + "/" + segment
		}
		breadcrumbs = append(breadcrumbs, Breadcrumb{Name: segment, Path: accumulated})
	}
	return breadcrumbs
}

func previewTypeForExtension(extension string) string {
	switch extension {
	case "pdf":
		return "pdf"
	case "png", "jpg", "jpeg", "gif", "webp", "bmp", "svg":
		return "image"
	case "txt", "md", "markdown", "log", "json", "yaml", "yml", "csv", "xml":
		return "text"
	case "html", "htm":
		return "html"
	default:
		return "other"
	}
}
