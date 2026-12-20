package photos

import (
	"chamberlain_mgmt/config"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"io/ioutil"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidPath  = errors.New("invalid photo path")
	ErrNotFound     = errors.New("photo path not found")
	ErrNotFile      = errors.New("photo target is not a file")
	ErrNotImage     = errors.New("photo target is not an image")
	ErrNotDirectory = errors.New("photo target is not a directory")
)

type (
	Breadcrumb struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	Entry struct {
		Name       string `json:"name"`
		Path       string `json:"path"`
		IsDir      bool   `json:"isDir"`
		Kind       string `json:"kind"`
		Size       int64  `json:"size"`
		ModTime    string `json:"modTime"`
		Extension  string `json:"extension"`
		Width      int    `json:"width,omitempty"`
		Height     int    `json:"height,omitempty"`
		MediaCount int    `json:"mediaCount,omitempty"`
		CoverPath  string `json:"coverPath,omitempty"`
	}
	Listing struct {
		Path        string       `json:"path"`
		Breadcrumbs []Breadcrumb `json:"breadcrumbs"`
		Page        int          `json:"page"`
		PageSize    int          `json:"pageSize"`
		Total       int          `json:"total"`
		TotalPages  int          `json:"totalPages"`
		Kind        string       `json:"kind"`
		DirCount    int          `json:"dirCount"`
		ImageCount  int          `json:"imageCount"`
		VideoCount  int          `json:"videoCount"`
		Entries     []Entry      `json:"entries"`
	}
	dirSummary struct {
		MediaCount int
		ImageCount int
		VideoCount int
		CoverPath  string
	}
	dirSummaryCacheItem struct {
		ModTime time.Time
		Summary dirSummary
	}
)

var (
	imageExtensions = map[string]bool{
		"jpg": true, "jpeg": true, "png": true, "gif": true, "bmp": true, "webp": true,
	}
	videoExtensions = map[string]bool{
		"mp4": true, "m4v": true, "mov": true, "webm": true, "ogv": true,
		"avi": true, "mpg": true, "mpeg": true, "wmv": true, "mkv": true, "3gp": true, "flv": true,
	}
	dirSummaryCache = struct {
		sync.Mutex
		items map[string]dirSummaryCacheItem
	}{items: make(map[string]dirSummaryCacheItem)}
)

const defaultCoverFileName = "封面.jpg"

func init() {
	rand.Seed(time.Now().UnixNano())
}

func photoConfig() (string, string) {
	rootPath := "/mnt/d/Photo"
	cacheDir := "/tmp/chamberlain-photo-thumbnails"
	if photoConfig := config.GetPhotoConfig(); photoConfig != nil {
		if strings.TrimSpace(photoConfig.RootPath) != "" {
			rootPath = photoConfig.RootPath
		}
		if strings.TrimSpace(photoConfig.ThumbnailCacheDir) != "" {
			cacheDir = photoConfig.ThumbnailCacheDir
		}
	}
	return rootPath, cacheDir
}

func List(relativePath string, page int, pageSize int, kind string, keyword string) (*Listing, error) {
	kind = normalizeKind(kind)
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 60
	}
	if pageSize > 120 {
		pageSize = 120
	}
	keyword = strings.ToLower(strings.TrimSpace(keyword))

	_, targetPath, cleanPath, err := resolveTarget(relativePath)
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
		return nil, ErrNotDirectory
	}

	rootPath, _ := photoConfig()
	rootResolved, err := filepath.EvalSymlinks(rootPath)
	if err != nil {
		return nil, ErrNotFound
	}

	dirEntries, err := ioutil.ReadDir(targetPath)
	if err != nil {
		return nil, err
	}
	directories := make([]os.FileInfo, 0)
	mediaFiles := make([]os.FileInfo, 0)
	imageCount := 0
	videoCount := 0
	dirCount := 0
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
		if isDir {
			dirCount++
			if keyword == "" || strings.Contains(strings.ToLower(name), keyword) {
				directories = append(directories, dirEntry)
			}
			continue
		}
		extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		mediaKind := KindForExtension(extension)
		if mediaKind == "" {
			continue
		}
		if mediaKind == "image" {
			imageCount++
		} else if mediaKind == "video" {
			videoCount++
		}
		if kind != "all" && mediaKind != kind {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(name), keyword) {
			continue
		}
		mediaFiles = append(mediaFiles, dirEntry)
	}

	sortFileInfos(directories)
	sortFileInfos(mediaFiles)

	total := len(directories) + len(mediaFiles)
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
		if page > totalPages {
			page = totalPages
		}
	} else {
		page = 1
	}

	entries := make([]Entry, 0)
	start := (page - 1) * pageSize
	if start < total {
		end := start + pageSize
		if end > total {
			end = total
		}
		combined := make([]os.FileInfo, 0, total)
		combined = append(combined, directories...)
		combined = append(combined, mediaFiles...)
		pageItems := combined[start:end]
		entries = make([]Entry, len(pageItems))
		metadataSemaphore := make(chan struct{}, 8)
		var waitGroup sync.WaitGroup
		for index, item := range pageItems {
			index := index
			item := item
			waitGroup.Add(1)
			go func() {
				defer waitGroup.Done()
				metadataSemaphore <- struct{}{}
				defer func() { <-metadataSemaphore }()
				name := item.Name()
				entryPath := name
				if cleanPath != "" {
					entryPath = cleanPath + "/" + name
				}
				modTime := item.ModTime().Format(time.RFC3339)
				if item.IsDir() || (item.Mode()&os.ModeSymlink != 0 && isDirectory(filepath.Join(targetPath, name))) {
					summary := directorySummary(rootResolved, targetPath, name, item.ModTime())
					entries[index] = Entry{
						Name:       name,
						Path:       entryPath,
						IsDir:      true,
						Kind:       "dir",
						ModTime:    modTime,
						MediaCount: summary.MediaCount,
						CoverPath:  summary.CoverPath,
					}
					return
				}
				extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
				mediaKind := KindForExtension(extension)
				width, height := 0, 0
				if mediaKind == "image" {
					fullPath := filepath.Join(targetPath, name)
					width, height = readImageDimensions(fullPath, extension)
				}
				entries[index] = Entry{
					Name:      name,
					Path:      entryPath,
					IsDir:     false,
					Kind:      mediaKind,
					Size:      item.Size(),
					ModTime:   modTime,
					Extension: extension,
					Width:     width,
					Height:    height,
				}
			}()
		}
		waitGroup.Wait()
	}

	return &Listing{
		Path:        cleanPath,
		Breadcrumbs: buildBreadcrumbs(cleanPath),
		Page:        page,
		PageSize:    pageSize,
		Total:       total,
		TotalPages:  totalPages,
		Kind:        kind,
		DirCount:    dirCount,
		ImageCount:  imageCount,
		VideoCount:  videoCount,
		Entries:     entries,
	}, nil
}

func isDirectory(fullPath string) bool {
	info, err := os.Stat(fullPath)
	return err == nil && info.IsDir()
}

func sortFileInfos(items []os.FileInfo) {
	sort.SliceStable(items, func(i, j int) bool {
		leftTime := items[i].ModTime()
		rightTime := items[j].ModTime()
		if !leftTime.Equal(rightTime) {
			return leftTime.After(rightTime)
		}
		leftName := strings.ToLower(items[i].Name())
		rightName := strings.ToLower(items[j].Name())
		if leftName == rightName {
			return items[i].Name() < items[j].Name()
		}
		return leftName < rightName
	})
}

func directorySummary(rootPath string, parentPath string, name string, modTime time.Time) dirSummary {
	fullPath := filepath.Join(parentPath, name)
	dirSummaryCache.Lock()
	cached, exists := dirSummaryCache.items[fullPath]
	dirSummaryCache.Unlock()
	if exists && cached.ModTime.Equal(modTime) {
		return cached.Summary
	}

	summary := dirSummary{}
	imagePaths := make([]string, 0)
	directCoverPath := ""
	nestedCoverPath := ""
	_ = filepath.Walk(fullPath, func(walkPath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if walkPath != fullPath && strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}
		extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(info.Name()), "."))
		mediaKind := KindForExtension(extension)
		if mediaKind == "" {
			return nil
		}
		summary.MediaCount++
		if mediaKind == "image" {
			summary.ImageCount++
			relativePath, relErr := filepath.Rel(rootPath, walkPath)
			if relErr == nil {
				slashPath := filepath.ToSlash(relativePath)
				imagePaths = append(imagePaths, slashPath)
				if strings.EqualFold(info.Name(), defaultCoverFileName) {
					if filepath.Dir(walkPath) == fullPath {
						if directCoverPath == "" {
							directCoverPath = slashPath
						}
					} else if nestedCoverPath == "" {
						nestedCoverPath = slashPath
					}
				}
			}
		} else if mediaKind == "video" {
			summary.VideoCount++
		}
		return nil
	})
	if directCoverPath != "" {
		summary.CoverPath = directCoverPath
	} else if nestedCoverPath != "" {
		summary.CoverPath = nestedCoverPath
	} else if len(imagePaths) > 0 {
		summary.CoverPath = imagePaths[rand.Intn(len(imagePaths))]
	}
	dirSummaryCache.Lock()
	dirSummaryCache.items[fullPath] = dirSummaryCacheItem{ModTime: modTime, Summary: summary}
	dirSummaryCache.Unlock()
	return summary
}

func ResolveFile(relativePath string) (string, string, error) {
	_, targetPath, cleanPath, err := resolveTarget(relativePath)
	if err != nil {
		return "", "", err
	}
	if cleanPath == "" {
		return "", "", ErrNotFile
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", ErrNotFound
		}
		return "", "", err
	}
	if targetInfo.IsDir() || !targetInfo.Mode().IsRegular() {
		return "", "", ErrNotFile
	}
	return targetPath, cleanPath, nil
}

func resolveTarget(relativePath string) (string, string, string, error) {
	cleanPath, err := cleanRelativePath(relativePath)
	if err != nil {
		return "", "", "", err
	}
	rootPath, _ := photoConfig()
	rootAbs, err := filepath.Abs(rootPath)
	if err != nil {
		return "", "", "", err
	}
	rootResolved, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", err
	}
	rootInfo, err := os.Stat(rootResolved)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", err
	}
	if !rootInfo.IsDir() {
		return "", "", "", ErrNotFound
	}

	candidatePath := filepath.Join(rootResolved, filepath.FromSlash(cleanPath))
	if !isSubPath(rootResolved, candidatePath) {
		return "", "", "", ErrInvalidPath
	}
	resolvedPath, err := filepath.EvalSymlinks(candidatePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", err
	}
	if !isSubPath(rootResolved, resolvedPath) {
		return "", "", "", ErrInvalidPath
	}
	return rootResolved, resolvedPath, cleanPath, nil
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

func buildBreadcrumbs(cleanPath string) []Breadcrumb {
	breadcrumbs := []Breadcrumb{{Name: "照片浏览", Path: ""}}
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

func normalizeKind(kind string) string {
	switch kind {
	case "image", "video":
		return kind
	default:
		return "all"
	}
}

func KindForExtension(extension string) string {
	extension = strings.ToLower(strings.TrimPrefix(extension, "."))
	if imageExtensions[extension] {
		return "image"
	}
	if videoExtensions[extension] {
		return "video"
	}
	return ""
}

func IsImageExtension(extension string) bool {
	extension = strings.ToLower(strings.TrimPrefix(extension, "."))
	return imageExtensions[extension]
}

func IsImagePath(filePath string) bool {
	return IsImageExtension(filepath.Ext(filePath))
}

func readImageDimensions(filePath string, extension string) (int, int) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0
	}
	defer file.Close()

	width, height := 0, 0
	switch extension {
	case "jpg", "jpeg", "png", "gif":
		imageConfig, _, decodeErr := image.DecodeConfig(file)
		if decodeErr != nil {
			return 0, 0
		}
		width, height = imageConfig.Width, imageConfig.Height
	case "bmp":
		width, height = readBMPDimensions(file)
	default:
		return 0, 0
	}
	if (extension == "jpg" || extension == "jpeg") && width > 0 && height > 0 {
		orientation := readJPEGOrientation(file)
		if orientation >= 5 && orientation <= 8 {
			width, height = height, width
		}
	}
	return width, height
}

func readBMPDimensions(file *os.File) (int, int) {
	header := make([]byte, 26)
	if _, err := file.ReadAt(header, 0); err != nil && err != io.EOF {
		return 0, 0
	}
	if len(header) < 26 || header[0] != 'B' || header[1] != 'M' {
		return 0, 0
	}
	width := int(int32(binary.LittleEndian.Uint32(header[18:22])))
	height := int(int32(binary.LittleEndian.Uint32(header[22:26])))
	if height < 0 {
		height = -height
	}
	if width < 0 {
		width = -width
	}
	return width, height
}
