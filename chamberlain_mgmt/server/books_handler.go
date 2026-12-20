package server

import (
	"chamberlain_mgmt/books"
	"chamberlain_mgmt/log"
	"github.com/gin-gonic/gin"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func GetBookCategoriesHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		context.JSON(http.StatusOK, books.GetCategories())
	}
}

func GetBookListingHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		categoryKey, _ := context.GetQuery("category")
		relativePath, _ := context.GetQuery("path")
		listing, err := books.List(categoryKey, relativePath)
		if err != nil {
			writeBookError(context, err)
			return
		}
		context.JSON(http.StatusOK, listing)
	}
}

func GetBookFileHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		categoryKey, _ := context.GetQuery("category")
		relativePath, _ := context.GetQuery("path")
		filePath, err := books.ResolveFile(categoryKey, relativePath)
		if err != nil {
			writeBookError(context, err)
			return
		}

		file, err := os.Open(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				writeBookError(context, books.ErrNotFound)
			} else {
				log.Error("failed to open book file %s: %s", filePath, err.Error())
				context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read book file"})
			}
			return
		}
		defer file.Close()

		fileInfo, err := file.Stat()
		if err != nil {
			log.Error("failed to stat book file %s: %s", filePath, err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read book file"})
			return
		}
		if fileInfo.IsDir() {
			writeBookError(context, books.ErrNotFile)
			return
		}

		extension := strings.ToLower(filepath.Ext(fileInfo.Name()))
		if contentType := bookContentType(extension); contentType != "" {
			context.Header("Content-Type", contentType)
		}
		disposition := "inline"
		downloadFlag, _ := context.GetQuery("download")
		if downloadFlag == "1" || strings.EqualFold(downloadFlag, "true") {
			disposition = "attachment"
		}
		context.Header("Content-Disposition", formatContentDisposition(disposition, fileInfo.Name()))
		context.Header("X-Content-Type-Options", "nosniff")
		http.ServeContent(context.Writer, context.Request, fileInfo.Name(), fileInfo.ModTime(), file)
	}
}

func writeBookError(context *gin.Context, err error) {
	switch err {
	case books.ErrUnknownCategory, books.ErrInvalidPath, books.ErrNotFile:
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case books.ErrNotFound:
		context.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Error("failed to read books: %s", err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read book storage"})
	}
}

func formatContentDisposition(disposition string, fileName string) string {
	extension := filepath.Ext(fileName)
	baseName := strings.TrimSuffix(fileName, extension)
	fallbackBase := sanitizeAsciiFileNamePart(baseName)
	if fallbackBase == "" {
		fallbackBase = "book"
	}
	fallbackName := fallbackBase
	fallbackExtension := sanitizeAsciiFileNamePart(strings.TrimPrefix(extension, "."))
	if fallbackExtension != "" {
		fallbackName = fallbackName + "." + fallbackExtension
	}
	encodedName := strings.ReplaceAll(url.PathEscape(fileName), "'", "%27")
	return disposition + `; filename="` + fallbackName + `"; filename*=UTF-8''` + encodedName
}

func sanitizeAsciiFileNamePart(value string) string {
	var builder strings.Builder
	for _, char := range value {
		isAsciiLetter := (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
		isAsciiDigit := char >= '0' && char <= '9'
		if char < 128 && (isAsciiLetter || isAsciiDigit || char == '.' || char == '-' || char == '_') {
			builder.WriteRune(char)
		} else if char == ' ' {
			builder.WriteByte('_')
		}
	}
	return strings.Trim(builder.String(), "._-")
}

func bookContentType(extension string) string {
	switch extension {
	case ".pdf":
		return "application/pdf"
	case ".txt", ".md", ".markdown", ".log", ".json", ".yaml", ".yml", ".csv", ".xml":
		return "text/plain; charset=utf-8"
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".bmp":
		return "image/bmp"
	case ".svg":
		return "image/svg+xml"
	}
	return mime.TypeByExtension(extension)
}
