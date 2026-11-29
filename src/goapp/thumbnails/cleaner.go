package thumbnails

import (
	"catears/ffs/goapp/cache"
	"context"
	"io/fs"
	"os"
	"path"
)

func isAlotOfErrors(totalCount, errorCount float64) bool {
	return totalCount > 100 && errorCount/totalCount > 0.1
}

func walkSingleDiskAndRemoveStaleThumbnails(ctx context.Context) {
	folder, err := cache.ThumbnailsFolder.Get()
	errCount := 0.0
	totalCount := 0.0
	if err == nil {
		err = fs.WalkDir(os.DirFS(folder), ".", func(fpath string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			totalCount += 1

			select {
			case <-ctx.Done():
				return nil
			default:
			}
			if d.Type().IsRegular() {
				info, err := d.Info()
				if err != nil {
					errCount += 1
					if isAlotOfErrors(totalCount, errCount) {
						return err
					}
					return nil
				}
				fullPath := path.Join(folder, fpath)
				if isStaleAndObsolete(info.ModTime()) {
					err = os.Remove(fullPath)
					if isAlotOfErrors(totalCount, errCount) {
						return err
					}
				}
			}

			return nil
		})
	}

	if err != nil {
		logger.Warnf("Errors when removing stale thumbnails (counted files: %s, failures %s): %s", totalCount, errCount, err)
	}
}

func FindAndRemoveStaleThumbnails(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	default:
		walkSingleDiskAndRemoveStaleThumbnails(ctx)
	}
}
