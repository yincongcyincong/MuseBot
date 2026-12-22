package http

import (
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

var (
	oneLayerDirPaths = make(map[string][]string)
	twoLayerDirPaths = make(map[string][][]string)
	validExtensions  = map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}
)

func initImg() {
	conf.BaseConfInfo.ImageDay = -1
	err := loadAllImagePaths()
	if err != nil {
		logger.Error("Failed to complete image path loading process", "error", err)
	}
}

func loadTwoLayerPaths(imageType string, dirPath string) error {
	categoryDirs, err := ioutil.ReadDir(dirPath)
	if err != nil {
		logger.Error("Failed to read 2-layer base directory", "directory", dirPath, "error", err)
		return err
	}

	var allPathsForThisType [][]string

	for _, catDir := range categoryDirs {
		if !catDir.IsDir() {
			continue
		}

		categoryName := catDir.Name()
		currentCategoryPath := filepath.Join(dirPath, categoryName)

		files, err := ioutil.ReadDir(currentCategoryPath)
		if err != nil {
			logger.Error("Failed to read 2-layer category directory", "directory", currentCategoryPath, "error", err)
			continue
		}

		var pathsInThisCategory []string
		for _, file := range files {
			if !file.IsDir() {
				ext := strings.ToLower(filepath.Ext(file.Name()))
				if validExtensions[ext] {
					fullPath := filepath.Join(currentCategoryPath, file.Name())
					pathsInThisCategory = append(pathsInThisCategory, fullPath)
				}
			}
		}

		if len(pathsInThisCategory) > 0 {
			allPathsForThisType = append(allPathsForThisType, pathsInThisCategory)
			logger.Info("Loaded 2-layer category paths", "type", imageType, "category", categoryName, "count", len(pathsInThisCategory))
		}
	}

	if len(allPathsForThisType) > 0 {
		twoLayerDirPaths[strings.ToLower(imageType)] = allPathsForThisType
	}

	return nil
}

func loadAllImagePaths() error {
	oneLayerDirPaths = make(map[string][]string)
	twoLayerDirPaths = make(map[string][][]string)

	dirs, err := ioutil.ReadDir(conf.BaseConfInfo.ImagePath)
	if err != nil {
		logger.Info("Failed to read image directory", "directory", conf.BaseConfInfo.ImagePath, "error", err)
		return nil
	}

	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}

		imageType := dir.Name()
		currentDirPath := filepath.Join(conf.BaseConfInfo.ImagePath, imageType)

		contents, err := ioutil.ReadDir(currentDirPath)
		if err != nil {
			logger.Error("Failed to read directory contents", "directory", currentDirPath, "error", err)
			continue
		}

		isTwoLayer := false
		for _, content := range contents {
			if content.IsDir() {
				isTwoLayer = true
				break
			}
		}

		if isTwoLayer {
			err = loadTwoLayerPaths(imageType, currentDirPath)
			if err != nil {
				logger.Error("Failed to load 2-layer paths", "type", imageType, "error", err)
			}
			continue
		}

		var paths []string
		for _, file := range contents {
			if !file.IsDir() {
				ext := strings.ToLower(filepath.Ext(file.Name()))
				if validExtensions[ext] {
					fullPath := filepath.Join(currentDirPath, file.Name())
					paths = append(paths, fullPath)
				}
			}
		}

		if len(paths) > 0 {
			oneLayerDirPaths[strings.ToLower(imageType)] = paths
			logger.Info("Loaded 1-layer image paths", "type", imageType, "count", len(paths))
		}
	}

	logger.Info("Image Loading Completed",
		"one_layer_types_count", len(oneLayerDirPaths),
		"two_layer_types_count", len(twoLayerDirPaths))

	lestTwoLayerNum := -1
	for _, paths := range twoLayerDirPaths {
		if lestTwoLayerNum == -1 {
			lestTwoLayerNum = len(paths)
		}
		if len(paths) < lestTwoLayerNum {
			lestTwoLayerNum = len(paths)
		}
	}

	if lestTwoLayerNum > 0 {
		conf.BaseConfInfo.ImageDay = time.Now().YearDay() % lestTwoLayerNum
	}

	return nil
}

func imageHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()
	imageType := strings.ToLower(query.Get("type"))
	if imageType == "" {
		logger.ErrorCtx(r.Context(), "Missing 'type' query parameter in image request")
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, "")
		return
	}

	rStr := query.Get("rand")
	rInt := utils.ParseInt(rStr)

	var imagePath string
	if _, ok := twoLayerDirPaths[imageType]; ok {
		dayIdx := time.Now().YearDay() % len(twoLayerDirPaths[imageType])
		imgNum := len(twoLayerDirPaths[imageType][dayIdx])
		imagePath = twoLayerDirPaths[imageType][dayIdx][int(rInt)%imgNum]
	} else if _, ok := oneLayerDirPaths[imageType]; ok {
		imgNum := len(oneLayerDirPaths[imageType])
		imagePath = oneLayerDirPaths[imageType][int(rInt)%imgNum]
	}

	selectedFileName := filepath.Base(imagePath)

	file, err := os.Open(imagePath)
	if err != nil {
		logger.ErrorCtx(r.Context(), "Failed to open image file", "file", imagePath, "error", err)
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, "")
		return
	}
	defer file.Close()

	mimeType := getMimeType(selectedFileName)
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("X-Selected-File", selectedFileName)

	_, err = io.Copy(w, file)
	if err != nil {
		logger.ErrorCtx(r.Context(), "Failed to copy image file to response", "file", imagePath, "error", err)
	}
}

func getMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogg":
		return "video/ogg"
	case ".txt":
		return "text/plain"
	case ".pdf":
		return "application/pdf"
	case ".csv":
		return "text/csv"
	case ".html", ".htm":
		return "text/html"
	default:
		return "application/octet-stream"
	}
}
