package thumbnail

import (
	"catears/ffs/lib/autofolder"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strings"
)

func ResolveThumbnailFolder(base autofolder.AutoFolder, diskId string, filePath string) autofolder.AutoFolder {
	if diskId == "" {
		return nil
	}
	// Index the thumbnail folders based on first six symbols of the file name with two levels of folders
	// For file names shorter than six symbols, just repeat the last symbol to get six symbols in total
	// We do not want all thumbnails in the same folder, using two levels of indirection should be sufficient
	diskId = strings.ReplaceAll(strings.ReplaceAll(diskId, "_", "__"), "/", "_")
	res := base.Sub(diskId)

	pathHash := sha256.Sum256([]byte(filePath))
	firstSixBytes := hex.EncodeToString(pathHash[:6])

	return res.Sub(firstSixBytes[:3]).Sub(firstSixBytes[3:6])
}

func BuildThumbnailPath(base autofolder.AutoFolder, diskId string, filePath string) (string, error) {
	folder, err := base.Get()
	if err != nil {
		return "", err
	}

	pathHash := sha256.Sum256([]byte(filePath))
	hexed := hex.EncodeToString(pathHash[:])

	return path.Join(folder, diskId, hexed[:3], hexed[3:6], hexed+".webp"), nil
}

func AsThumbnailName(filePath string) string {
	hashVal := sha256.Sum256([]byte(filePath))
	return hex.EncodeToString(hashVal[:]) + ".webp"
}
