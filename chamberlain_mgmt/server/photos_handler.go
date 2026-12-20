package server

import (
	"chamberlain_mgmt/log"
	"chamberlain_mgmt/photos"
	"github.com/gin-gonic/gin"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func GetPhotoListingHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		relativePath, _ := context.GetQuery("path")
		kind, _ := context.GetQuery("kind")
		keyword, _ := context.GetQuery("q")
		pageValue, _ := context.GetQuery("page")
		pageSizeValue, _ := context.GetQuery("pageSize")
		page, _ := strconv.Atoi(pageValue)
		pageSize, _ := strconv.Atoi(pageSizeValue)

		listing, err := photos.List(relativePath, page, pageSize, kind, keyword)
		if err != nil {
			writePhotoError(context, err)
			return
		}
		context.JSON(http.StatusOK, listing)
	}
}

func GetPhotoFileHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		relativePath, _ := context.GetQuery("path")
		filePath, _, err := photos.ResolveFile(relativePath)
		if err != nil {
			writePhotoError(context, err)
			return
		}
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				writePhotoError(context, photos.ErrNotFound)
			} else {
				log.Error("failed to stat photo file %s: %s", filePath, err.Error())
				context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read photo file"})
			}
			return
		}
		if fileInfo.IsDir() {
			writePhotoError(context, photos.ErrNotFile)
			return
		}
		downloadValue, _ := context.GetQuery("download")
		download := downloadValue == "1" || strings.EqualFold(downloadValue, "true")
		servePhotoFile(context, filePath, fileInfo, download)
	}
}

func GetPhotoThumbnailHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		relativePath, _ := context.GetQuery("path")
		filePath, cleanPath, err := photos.ResolveFile(relativePath)
		if err != nil {
			writePhotoError(context, err)
			return
		}
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				writePhotoError(context, photos.ErrNotFound)
			} else {
				log.Error("failed to stat photo file %s: %s", filePath, err.Error())
				context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read photo file"})
			}
			return
		}
		extension := strings.ToLower(filepath.Ext(fileInfo.Name()))
		if !photos.IsImageExtension(extension) {
			writePhotoError(context, photos.ErrNotImage)
			return
		}
		sizeValue, _ := context.GetQuery("size")
		size, _ := strconv.Atoi(sizeValue)
		thumbnailPath, err := photos.EnsureThumbnail(filePath, cleanPath, fileInfo, size)
		if err != nil {
			log.Warn("failed to generate photo thumbnail %s: %s, serving original file", cleanPath, err.Error())
			servePhotoFile(context, filePath, fileInfo, false)
			return
		}
		thumbnailFile, err := os.Open(thumbnailPath)
		if err != nil {
			log.Warn("failed to open photo thumbnail %s: %s, serving original file", cleanPath, err.Error())
			servePhotoFile(context, filePath, fileInfo, false)
			return
		}
		defer thumbnailFile.Close()

		context.Header("Content-Type", "image/jpeg")
		context.Header("Content-Disposition", "inline")
		context.Header("Cache-Control", "public, max-age=86400")
		context.Header("X-Content-Type-Options", "nosniff")
		http.ServeContent(context.Writer, context.Request, "thumbnail.jpg", fileInfo.ModTime(), thumbnailFile)
	}
}

func servePhotoFile(context *gin.Context, filePath string, fileInfo os.FileInfo, download bool) {
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			writePhotoError(context, photos.ErrNotFound)
		} else {
			log.Error("failed to open photo file %s: %s", filePath, err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read photo file"})
		}
		return
	}
	defer file.Close()

	extension := strings.ToLower(filepath.Ext(fileInfo.Name()))
	if contentType := photoContentType(extension); contentType != "" {
		context.Header("Content-Type", contentType)
	}
	disposition := "inline"
	if download {
		disposition = "attachment"
	}
	context.Header("Content-Disposition", formatContentDisposition(disposition, fileInfo.Name()))
	context.Header("Cache-Control", "public, max-age=3600")
	context.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(context.Writer, context.Request, fileInfo.Name(), fileInfo.ModTime(), file)
}

func writePhotoError(context *gin.Context, err error) {
	switch err {
	case photos.ErrInvalidPath, photos.ErrNotFile, photos.ErrNotImage, photos.ErrNotDirectory:
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case photos.ErrNotFound:
		context.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Error("failed to read photos: %s", err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read photo storage"})
	}
}

func photoContentType(extension string) string {
	switch extension {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".webp":
		return "image/webp"
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".webm":
		return "video/webm"
	case ".ogv":
		return "video/ogg"
	case ".avi":
		return "video/x-msvideo"
	case ".mpg", ".mpeg":
		return "video/mpeg"
	case ".wmv":
		return "video/x-ms-wmv"
	case ".mkv":
		return "video/x-matroska"
	case ".3gp":
		return "video/3gpp"
	case ".flv":
		return "video/x-flv"
	}
	return mime.TypeByExtension(extension)
}
