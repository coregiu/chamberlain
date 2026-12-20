package photos

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/ioutil"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const (
	defaultThumbnailSize = 360
	minThumbnailSize     = 120
	maxThumbnailSize     = 800
)

var (
	thumbnailKeyLocks  sync.Map
	thumbnailSemaphore = make(chan struct{}, thumbnailConcurrency())
)

func thumbnailConcurrency() int {
	concurrency := runtime.NumCPU()
	if concurrency < 2 {
		concurrency = 2
	}
	if concurrency > 3 {
		concurrency = 3
	}
	return concurrency
}

func NormalizeThumbnailSize(size int) int {
	if size <= 0 {
		return defaultThumbnailSize
	}
	if size < minThumbnailSize {
		return minThumbnailSize
	}
	if size > maxThumbnailSize {
		return maxThumbnailSize
	}
	return size
}

func EnsureThumbnail(filePath string, cleanPath string, fileInfo os.FileInfo, size int) (string, error) {
	size = NormalizeThumbnailSize(size)
	_, cacheDir := photoConfig()
	cacheKeySource := cleanPath + "|" + strconv.FormatInt(fileInfo.Size(), 10) + "|" +
		strconv.FormatInt(fileInfo.ModTime().UnixNano(), 10) + "|" + strconv.Itoa(size)
	hashBytes := sha256.Sum256([]byte(cacheKeySource))
	cacheKey := hex.EncodeToString(hashBytes[:])
	cachePath := filepath.Join(cacheDir, cacheKey+".jpg")

	if cachedInfo, err := os.Stat(cachePath); err == nil && !cachedInfo.IsDir() {
		return cachePath, nil
	}

	unlock := lockThumbnailKey(cacheKey)
	defer unlock()
	if cachedInfo, err := os.Stat(cachePath); err == nil && !cachedInfo.IsDir() {
		return cachePath, nil
	}

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", err
	}

	thumbnailSemaphore <- struct{}{}
	defer func() { <-thumbnailSemaphore }()

	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(filePath), "."))
	orientation := 1
	if extension == "jpg" || extension == "jpeg" {
		orientation = readJPEGOrientation(file)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	sourceImage, _, err := image.Decode(file)
	if err != nil {
		return "", err
	}
	thumbnailImage := resizeAndOrient(sourceImage, orientation, size)

	tempFile, err := ioutil.TempFile(cacheDir, ".thumbnail-*.jpg")
	if err != nil {
		return "", err
	}
	tempPath := tempFile.Name()
	encodeErr := jpeg.Encode(tempFile, thumbnailImage, &jpeg.Options{Quality: 78})
	closeErr := tempFile.Close()
	if encodeErr != nil {
		_ = os.Remove(tempPath)
		return "", encodeErr
	}
	if closeErr != nil {
		_ = os.Remove(tempPath)
		return "", closeErr
	}
	if err := os.Rename(tempPath, cachePath); err != nil {
		_ = os.Remove(tempPath)
		return "", err
	}
	return cachePath, nil
}

func lockThumbnailKey(key string) func() {
	value, _ := thumbnailKeyLocks.LoadOrStore(key, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

func resizeAndOrient(source image.Image, orientation int, maxSize int) image.Image {
	bounds := source.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return source
	}
	if orientation < 1 || orientation > 8 {
		orientation = 1
	}
	outputWidth, outputHeight := width, height
	if orientation >= 5 {
		outputWidth, outputHeight = height, width
	}
	targetWidth, targetHeight := outputWidth, outputHeight
	maxDimension := outputWidth
	if outputHeight > maxDimension {
		maxDimension = outputHeight
	}
	if maxDimension > maxSize {
		scale := float64(maxSize) / float64(maxDimension)
		targetWidth = int(math.Round(float64(outputWidth) * scale))
		targetHeight = int(math.Round(float64(outputHeight) * scale))
		if targetWidth < 1 {
			targetWidth = 1
		}
		if targetHeight < 1 {
			targetHeight = 1
		}
	}
	if orientation == 1 && targetWidth == width && targetHeight == height {
		return source
	}

	destination := image.NewNRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	scaleX := float64(outputWidth) / float64(targetWidth)
	scaleY := float64(outputHeight) / float64(targetHeight)
	for destY := 0; destY < targetHeight; destY++ {
		orientedY := (float64(destY)+0.5)*scaleY - 0.5
		if orientedY < 0 {
			orientedY = 0
		} else if orientedY > float64(outputHeight-1) {
			orientedY = float64(outputHeight - 1)
		}
		for destX := 0; destX < targetWidth; destX++ {
			orientedX := (float64(destX)+0.5)*scaleX - 0.5
			if orientedX < 0 {
				orientedX = 0
			} else if orientedX > float64(outputWidth-1) {
				orientedX = float64(outputWidth - 1)
			}
			sourceX, sourceY := orientedToSource(orientation, width, height, orientedX, orientedY)
			red, green, blue := sampleBilinear(source, bounds, sourceX, sourceY)
			destination.SetNRGBA(destX, destY, color.NRGBA{R: red, G: green, B: blue, A: 255})
		}
	}
	return destination
}

func orientedToSource(orientation int, width int, height int, x float64, y float64) (float64, float64) {
	maxX := float64(width - 1)
	maxY := float64(height - 1)
	switch orientation {
	case 2:
		return maxX - x, y
	case 3:
		return maxX - x, maxY - y
	case 4:
		return x, maxY - y
	case 5:
		return y, x
	case 6:
		return y, maxY - x
	case 7:
		return maxX - y, maxY - x
	case 8:
		return maxX - y, x
	default:
		return x, y
	}
}

func sampleBilinear(source image.Image, bounds image.Rectangle, x float64, y float64) (uint8, uint8, uint8) {
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return 0, 0, 0
	}
	maxX := float64(width - 1)
	maxY := float64(height - 1)
	if x < 0 {
		x = 0
	} else if x > maxX {
		x = maxX
	}
	if y < 0 {
		y = 0
	} else if y > maxY {
		y = maxY
	}
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := x0 + 1
	if x1 >= width {
		x1 = width - 1
	}
	y1 := y0 + 1
	if y1 >= height {
		y1 = height - 1
	}
	fx := x - float64(x0)
	fy := y - float64(y0)
	w00 := (1 - fx) * (1 - fy)
	w10 := fx * (1 - fy)
	w01 := (1 - fx) * fy
	w11 := fx * fy

	r00, g00, b00, _ := source.At(bounds.Min.X+x0, bounds.Min.Y+y0).RGBA()
	r10, g10, b10, _ := source.At(bounds.Min.X+x1, bounds.Min.Y+y0).RGBA()
	r01, g01, b01, _ := source.At(bounds.Min.X+x0, bounds.Min.Y+y1).RGBA()
	r11, g11, b11, _ := source.At(bounds.Min.X+x1, bounds.Min.Y+y1).RGBA()

	red := (float64(r00)*w00 + float64(r10)*w10 + float64(r01)*w01 + float64(r11)*w11) / 257.0
	green := (float64(g00)*w00 + float64(g10)*w10 + float64(g01)*w01 + float64(g11)*w11) / 257.0
	blue := (float64(b00)*w00 + float64(b10)*w10 + float64(b01)*w01 + float64(b11)*w11) / 257.0
	return clampColor(red), clampColor(green), clampColor(blue)
}

func clampColor(value float64) uint8 {
	rounded := math.Round(value)
	if rounded < 0 {
		return 0
	}
	if rounded > 255 {
		return 255
	}
	return uint8(rounded)
}

func readJPEGOrientation(file *os.File) int {
	buffer := make([]byte, 256*1024)
	readCount, err := file.ReadAt(buffer, 0)
	if err != nil && err != io.EOF {
		return 1
	}
	if readCount <= 0 {
		return 1
	}
	return parseEXIFOrientation(buffer[:readCount])
}

func parseEXIFOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	offset := 2
	for offset+1 < len(data) {
		if data[offset] != 0xFF {
			offset++
			continue
		}
		for offset < len(data) && data[offset] == 0xFF {
			offset++
		}
		if offset >= len(data) {
			break
		}
		marker := data[offset]
		offset++
		if marker == 0xD9 || marker == 0xDA {
			break
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}
		if offset+2 > len(data) {
			break
		}
		segmentLength := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if segmentLength < 2 {
			break
		}
		segmentStart := offset + 2
		segmentEnd := offset + segmentLength
		if segmentEnd > len(data) {
			break
		}
		if marker == 0xE1 && segmentEnd-segmentStart >= 6 &&
			string(data[segmentStart:segmentStart+6]) == "Exif\x00\x00" {
			return parseTIFFOrientation(data[segmentStart+6 : segmentEnd])
		}
		offset = segmentEnd
	}
	return 1
}

func parseTIFFOrientation(tiffData []byte) int {
	if len(tiffData) < 8 {
		return 1
	}
	var byteOrder binary.ByteOrder
	switch string(tiffData[0:2]) {
	case "II":
		byteOrder = binary.LittleEndian
	case "MM":
		byteOrder = binary.BigEndian
	default:
		return 1
	}
	if byteOrder.Uint16(tiffData[2:4]) != 42 {
		return 1
	}
	ifdOffset := int(byteOrder.Uint32(tiffData[4:8]))
	if ifdOffset < 8 || ifdOffset+2 > len(tiffData) {
		return 1
	}
	entryCount := int(byteOrder.Uint16(tiffData[ifdOffset : ifdOffset+2]))
	position := ifdOffset + 2
	for index := 0; index < entryCount; index++ {
		if position+12 > len(tiffData) {
			break
		}
		tag := byteOrder.Uint16(tiffData[position : position+2])
		format := byteOrder.Uint16(tiffData[position+2 : position+4])
		count := byteOrder.Uint32(tiffData[position+4 : position+8])
		if tag == 0x0112 && format == 3 && count == 1 {
			orientation := int(byteOrder.Uint16(tiffData[position+8 : position+10]))
			if orientation >= 1 && orientation <= 8 {
				return orientation
			}
			return 1
		}
		position += 12
	}
	return 1
}
