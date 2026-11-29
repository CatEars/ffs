package thumbnails

import (
	"catears/ffs/goapp/cache"
	"context"
	"io/fs"
	"os"
	"path"
)

func walkSingleDiskAndRemoveStaleThumbnails(ctx context.Context) {
	folder, err := cache.ThumbnailsFolder.Get()
	if err == nil {
		err = fs.WalkDir(os.DirFS(folder), ".", func(fpath string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			select {
			case <-ctx.Done():
				return nil
			default:
			}
			if d.Type().IsRegular() {
				info, err := d.Info()
				if err != nil {
					return err
				}
				fullPath := path.Join(folder, fpath)
				if isStaleAndObsolete(info.ModTime()) {
					// TODO: Handle error?
					os.Remove(fullPath)
				}
			}

			return nil
		})
	}

	if err != nil {
		logger.Warnf("Error when removing stale thumbnails: %s", err)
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
