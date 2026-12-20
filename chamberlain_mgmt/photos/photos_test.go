package photos

import (
	"chamberlain_mgmt/config"
	"image"
	"image/color"
	"image/jpeg"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupPhotoTest(t *testing.T) (string, func()) {
	rootPath, err := ioutil.TempDir("", "chamberlain-photos-test")
	if err != nil {
		t.Fatal(err)
	}
	cachePath, err := ioutil.TempDir("", "chamberlain-photos-cache")
	if err != nil {
		_ = os.RemoveAll(rootPath)
		t.Fatal(err)
	}
	photoConfig := config.GetPhotoConfig()
	originalConfig := *photoConfig
	photoConfig.RootPath = rootPath
	photoConfig.ThumbnailCacheDir = cachePath

	albumPath := filepath.Join(rootPath, "album1")
	if err := os.MkdirAll(filepath.Join(albumPath, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rootPath, "album2"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(rootPath, "loose.jpg"), []byte("not-a-real-jpeg"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writeTestJPEG(filepath.Join(albumPath, "a.jpg"), 240, 120, color.RGBA{R: 220, G: 40, B: 40, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeTestJPEG(filepath.Join(albumPath, "b.jpg"), 40, 80, color.RGBA{R: 40, G: 220, B: 40, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeTestJPEG(filepath.Join(albumPath, "sub", "c.jpg"), 30, 20, color.RGBA{R: 40, G: 40, B: 220, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(albumPath, "clip.mp4"), []byte("fake-video"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(albumPath, "Thumbs.db"), []byte("db"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(albumPath, ".hidden.jpg"), []byte("hidden"), 0644); err != nil {
		t.Fatal(err)
	}
	return rootPath, func() {
		*photoConfig = originalConfig
		_ = os.RemoveAll(rootPath)
		_ = os.RemoveAll(cachePath)
	}
}

func writeTestJPEG(filePath string, width int, height int, fill color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, fill)
		}
	}
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
}

func TestListRootDirectoriesFirstAndSummary(t *testing.T) {
	_, cleanup := setupPhotoTest(t)
	defer cleanup()

	listing, err := List("", 1, 60, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	if listing.Path != "" || len(listing.Breadcrumbs) != 1 || listing.Breadcrumbs[0].Name != "照片浏览" {
		t.Fatalf("unexpected listing metadata: %+v", listing)
	}
	if listing.DirCount != 2 || listing.ImageCount != 1 || listing.VideoCount != 0 {
		t.Fatalf("unexpected counts: %+v", listing)
	}
	if len(listing.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(listing.Entries))
	}
	if !listing.Entries[0].IsDir || listing.Entries[0].Name != "album1" ||
		!listing.Entries[1].IsDir || listing.Entries[1].Name != "album2" {
		t.Fatalf("directories should be first: %+v", listing.Entries)
	}
	if listing.Entries[0].MediaCount != 4 {
		t.Fatalf("expected recursive media count 4, got %d", listing.Entries[0].MediaCount)
	}
	coverPath := listing.Entries[0].CoverPath
	if coverPath != "album1/a.jpg" && coverPath != "album1/b.jpg" && coverPath != "album1/sub/c.jpg" {
		t.Fatalf("unexpected cover path: %s", coverPath)
	}
	if listing.Entries[2].IsDir || listing.Entries[2].Kind != "image" ||
		listing.Entries[2].Width != 0 || listing.Entries[2].Height != 0 {
		t.Fatalf("unexpected loose file entry: %+v", listing.Entries[2])
	}
}

func TestListSortsByTimeDescending(t *testing.T) {
	rootPath, cleanup := setupPhotoTest(t)
	defer cleanup()

	baseTime := time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local)
	setModTime := func(relativePath string, offset time.Duration) {
		targetPath := filepath.Join(rootPath, filepath.FromSlash(relativePath))
		modifiedTime := baseTime.Add(offset)
		if err := os.Chtimes(targetPath, modifiedTime, modifiedTime); err != nil {
			t.Fatal(err)
		}
	}
	setModTime("album1/a.jpg", 1*time.Hour)
	setModTime("album1/clip.mp4", 2*time.Hour)
	setModTime("album1/b.jpg", 3*time.Hour)
	setModTime("album1", 1*time.Hour)
	setModTime("album2", 2*time.Hour)

	albumListing, err := List("album1", 1, 60, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	expectedOrder := []string{"sub", "b.jpg", "clip.mp4", "a.jpg"}
	if len(albumListing.Entries) != len(expectedOrder) {
		t.Fatalf("expected %d entries, got %d", len(expectedOrder), len(albumListing.Entries))
	}
	for index, expectedName := range expectedOrder {
		if albumListing.Entries[index].Name != expectedName {
			t.Fatalf("expected entry %d to be %s, got %s", index, expectedName, albumListing.Entries[index].Name)
		}
	}

	rootListing, err := List("", 1, 60, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rootListing.Entries) != 3 || rootListing.Entries[0].Name != "album2" ||
		rootListing.Entries[1].Name != "album1" || rootListing.Entries[2].Name != "loose.jpg" {
		t.Fatalf("unexpected time sorted root listing: %+v", rootListing.Entries)
	}
}

func TestListPrefersDefaultCoverFile(t *testing.T) {
	rootPath, cleanup := setupPhotoTest(t)
	defer cleanup()

	coverPath := filepath.Join(rootPath, "album2", defaultCoverFileName)
	if err := writeTestJPEG(coverPath, 20, 20, color.RGBA{R: 200, G: 200, B: 200, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeTestJPEG(filepath.Join(rootPath, "album2", "z.jpg"), 20, 20, color.RGBA{R: 10, G: 10, B: 10, A: 255}); err != nil {
		t.Fatal(err)
	}

	listing, err := List("", 1, 60, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	var albumEntry *Entry
	for index := range listing.Entries {
		if listing.Entries[index].Name == "album2" {
			albumEntry = &listing.Entries[index]
			break
		}
	}
	if albumEntry == nil {
		t.Fatal("album2 not found")
	}
	if albumEntry.CoverPath != "album2/"+defaultCoverFileName {
		t.Fatalf("expected default cover file, got %s", albumEntry.CoverPath)
	}

	if err := os.Remove(coverPath); err != nil {
		t.Fatal(err)
	}
	// Make sure the directory cache is invalidated even on coarse timestamp filesystems.
	nextTime := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(filepath.Join(rootPath, "album2"), nextTime, nextTime); err != nil {
		t.Fatal(err)
	}
	listing, err = List("", 1, 60, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range listing.Entries {
		if entry.Name == "album2" {
			if entry.CoverPath != "album2/z.jpg" {
				t.Fatalf("expected random fallback cover z.jpg, got %s", entry.CoverPath)
			}
			return
		}
	}
	t.Fatal("album2 not found after removing cover")
}

func TestListAlbumFilterPaginationAndSearch(t *testing.T) {
	_, cleanup := setupPhotoTest(t)
	defer cleanup()

	listing, err := List("album1", 1, 60, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	if listing.DirCount != 1 || listing.ImageCount != 2 || listing.VideoCount != 1 {
		t.Fatalf("unexpected album counts: %+v", listing)
	}
	if len(listing.Entries) != 4 || !listing.Entries[0].IsDir || listing.Entries[0].Name != "sub" {
		t.Fatalf("expected sub directory plus 3 media files: %+v", listing.Entries)
	}
	foundImage := false
	for _, entry := range listing.Entries {
		if entry.Name == "a.jpg" {
			foundImage = true
			if entry.Width != 240 || entry.Height != 120 || entry.Kind != "image" {
				t.Fatalf("unexpected image metadata: %+v", entry)
			}
		}
		if entry.Name == "Thumbs.db" || entry.Name == ".hidden.jpg" {
			t.Fatalf("non media file should be hidden: %s", entry.Name)
		}
	}
	if !foundImage {
		t.Fatal("a.jpg not found")
	}

	imagesOnly, err := List("album1", 1, 60, "image", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(imagesOnly.Entries) != 3 || imagesOnly.Total != 3 {
		t.Fatalf("expected sub dir plus 2 images, got %+v", imagesOnly.Entries)
	}
	videosOnly, err := List("album1", 1, 1, "video", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(videosOnly.Entries) != 1 || videosOnly.Entries[0].Name != "sub" ||
		videosOnly.TotalPages != 2 {
		t.Fatalf("unexpected video listing first page: %+v", videosOnly)
	}
	videosOnlySecondPage, err := List("album1", 2, 1, "video", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(videosOnlySecondPage.Entries) != 1 || videosOnlySecondPage.Entries[0].Name != "clip.mp4" ||
		videosOnlySecondPage.Entries[0].Kind != "video" {
		t.Fatalf("unexpected video listing second page: %+v", videosOnlySecondPage)
	}
	searched, err := List("album1", 1, 60, "all", "a.J")
	if err != nil {
		t.Fatal(err)
	}
	if len(searched.Entries) != 1 || searched.Entries[0].Name != "a.jpg" {
		t.Fatalf("unexpected search result: %+v", searched.Entries)
	}
	secondPage, err := List("album1", 2, 2, "all", "")
	if err != nil {
		t.Fatal(err)
	}
	if secondPage.Page != 2 || len(secondPage.Entries) != 2 || secondPage.TotalPages != 2 {
		t.Fatalf("unexpected second page: %+v", secondPage)
	}
}

func TestRejectTraversalAndResolveFile(t *testing.T) {
	rootPath, cleanup := setupPhotoTest(t)
	defer cleanup()

	invalidPaths := []string{"../", "/etc/passwd", "album1/../../album2", "album1\\..\\.."}
	for _, invalidPath := range invalidPaths {
		if _, err := List(invalidPath, 1, 60, "all", ""); err != ErrInvalidPath {
			t.Fatalf("expected invalid path for %s, got %v", invalidPath, err)
		}
	}
	if _, _, err := ResolveFile("album1/sub"); err != ErrNotFile {
		t.Fatalf("expected not file error, got %v", err)
	}
	resolved, cleanPath, err := ResolveFile("album1/sub/c.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if cleanPath != "album1/sub/c.jpg" {
		t.Fatalf("unexpected clean path: %s", cleanPath)
	}
	expected, _ := filepath.EvalSymlinks(filepath.Join(rootPath, "album1", "sub", "c.jpg"))
	if resolved != expected {
		t.Fatalf("expected %s, got %s", expected, resolved)
	}
	if _, err := List("missing", 1, 60, "all", ""); err != ErrNotFound {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestRejectSymlinkEscape(t *testing.T) {
	rootPath, cleanup := setupPhotoTest(t)
	defer cleanup()

	outsidePath, err := ioutil.TempDir("", "chamberlain-photos-outside")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(outsidePath)
	if err := ioutil.WriteFile(filepath.Join(outsidePath, "secret.jpg"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(rootPath, "album1", "escape")
	if err := os.Symlink(outsidePath, linkPath); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if _, _, err := ResolveFile("album1/escape/secret.jpg"); err != ErrInvalidPath {
		t.Fatalf("expected invalid path error, got %v", err)
	}
}

func TestEnsureThumbnail(t *testing.T) {
	rootPath, cleanup := setupPhotoTest(t)
	defer cleanup()

	imagePath := filepath.Join(rootPath, "album1", "a.jpg")
	fileInfo, err := os.Stat(imagePath)
	if err != nil {
		t.Fatal(err)
	}
	thumbnailPath, err := EnsureThumbnail(imagePath, "album1/a.jpg", fileInfo, 120)
	if err != nil {
		t.Fatal(err)
	}
	thumbnailFile, err := os.Open(thumbnailPath)
	if err != nil {
		t.Fatal(err)
	}
	imageConfig, err := jpeg.DecodeConfig(thumbnailFile)
	_ = thumbnailFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	if imageConfig.Width != 120 || imageConfig.Height != 60 {
		t.Fatalf("unexpected thumbnail size: %dx%d", imageConfig.Width, imageConfig.Height)
	}
	cachedPath, err := EnsureThumbnail(imagePath, "album1/a.jpg", fileInfo, 120)
	if err != nil {
		t.Fatal(err)
	}
	if cachedPath != thumbnailPath {
		t.Fatalf("expected cached thumbnail path %s, got %s", thumbnailPath, cachedPath)
	}
}

func TestParseEXIFOrientationAndRotate(t *testing.T) {
	data := []byte{0xFF, 0xD8}
	tiff := []byte{
		'I', 'I', 42, 0,
		8, 0, 0, 0,
		1, 0,
		0x12, 0x01,
		3, 0,
		1, 0, 0, 0,
		6, 0, 0, 0,
		0, 0, 0, 0,
	}
	app1Length := 2 + 6 + len(tiff)
	data = append(data, 0xFF, 0xE1, byte(app1Length>>8), byte(app1Length))
	data = append(data, []byte("Exif\x00\x00")...)
	data = append(data, tiff...)
	if orientation := parseEXIFOrientation(data); orientation != 6 {
		t.Fatalf("expected orientation 6, got %d", orientation)
	}

	source := image.NewRGBA(image.Rect(0, 0, 2, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	source.SetRGBA(1, 0, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	rotated := resizeAndOrient(source, 6, 100)
	bounds := rotated.Bounds()
	if bounds.Dx() != 1 || bounds.Dy() != 2 {
		t.Fatalf("expected rotated dimensions 1x2, got %dx%d", bounds.Dx(), bounds.Dy())
	}
	top := color.NRGBAModel.Convert(rotated.At(0, 0)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(rotated.At(0, 1)).(color.NRGBA)
	if top.R < 200 || top.B > 50 {
		t.Fatalf("expected top pixel red, got %+v", top)
	}
	if bottom.B < 200 || bottom.R > 50 {
		t.Fatalf("expected bottom pixel blue, got %+v", bottom)
	}
}
