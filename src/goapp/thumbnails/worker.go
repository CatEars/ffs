package thumbnails

import (
	"catears/ffs/goapp/cache"
	"catears/ffs/goapp/disks"
	"catears/ffs/goapp/thumbnails/nailers"
	"catears/ffs/lib/autofolder"
	"catears/ffs/lib/chanutil"
	d "catears/ffs/lib/disks"
	"catears/ffs/lib/ffslog"
	filetype "catears/ffs/lib/file-type"
	"catears/ffs/lib/functional"
	"catears/ffs/lib/thumbnail"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"time"
)

type Unnailer struct {
}

func (*Unnailer) Generate(ctx *nailers.NailerContext) error {
	return nil
}

var logger = ffslog.FindOrCreateLogger("Thumbnail")
var videoNailer = &nailers.VideoNailer{}
var imageNailer = &nailers.ImageNailer{}
var audioNailer = &nailers.AudioNailer{}
var theUnnailer nailers.Nailer = &Unnailer{}

// TODO: Only run nailers if dependencies exist

var isOldThumbnailDuration time.Duration = time.Hour * 24 * 3
var isObsoleteThumbnailDuration time.Duration = isOldThumbnailDuration + time.Hour*24

func isStale(t time.Time) bool {
	return t.Before(time.Now().Add(-isOldThumbnailDuration))
}

func isStaleAndObsolete(t time.Time) bool {
	return t.Before(time.Now().Add(-isObsoleteThumbnailDuration))
}

func copyFile(destination, source string) error {
	destFile, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer destFile.Close()

	srcFile, err := os.Open(source)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	_, err = io.Copy(destFile, srcFile)
	return err
}

func selectNailer(ftype filetype.FileType) nailers.Nailer {
	if ftype == filetype.Audio {
		return audioNailer
	} else if ftype == filetype.Image {
		return imageNailer
	} else if ftype == filetype.Video {
		return videoNailer
	}
	return theUnnailer
}

type thumbnailRequest struct {
	disk     d.Disk
	filepath string
}

type promotionRequest struct {
	filepath        string
	diskId          string
	targetDirectory autofolder.AutoFolder
}

var fastThumbnailChannel chan thumbnailRequest = make(chan thumbnailRequest, 1000)
var slowThumbnailChannel chan thumbnailRequest = make(chan thumbnailRequest, 1000)
var promotionThumbnailChannel chan promotionRequest = make(chan promotionRequest, 100)

func FastThumbnailWorkerThread(ctx context.Context) error {
	doneChan := ctx.Done()
	maxLoops := 1000
	for i := 0; i < maxLoops; i++ {
		select {
		case <-doneChan:
			return nil
		case req := <-fastThumbnailChannel:
			if chanutil.IsDone(doneChan) {
				return nil
			}
			logger.Infof("Fast thumb got %s", req.filepath)
			err := produceThumbnail(req)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func SlowThumbnailWorkerThread(ctx context.Context) error {
	doneChan := ctx.Done()
	// Prioritize doneChan and prioritized channel over normal channel
	maxLoops := 1000
	loops := 0
	for {
		select {
		case <-doneChan:
			return nil
		case req := <-fastThumbnailChannel:
			logger.Infof("Fast thumb got %s", req.filepath)
			err := produceThumbnail(req)
			if err != nil {
				return err
			}
		// Ensure that promotion takes precedence over "normal" so that a full promotion
		// queue does not deadlock thumbnail creation
		case req := <-promotionThumbnailChannel:
			logger.Infof("Slow thumb got %s", req.filepath)
			err := promoteThumbnail(req)
			if err != nil {
				return err
			}
		default:
			select {
			case <-doneChan:
				return nil
			case req := <-fastThumbnailChannel:
				logger.Infof("Fast thumb got %s", req.filepath)
				err := produceThumbnail(req)
				if err != nil {
					return err
				}
			case req := <-slowThumbnailChannel:
				logger.Infof("Slow thumb got %s", req.filepath)
				err := produceThumbnail(req)
				if err != nil {
					return err
				}
			case req := <-promotionThumbnailChannel:
				err := promoteThumbnail(req)
				if err != nil {
					return err
				}
			case <-time.After(time.Second * 5):
				// Intentionally left empty
			}
		}
		loops += 1
		if loops > maxLoops {
			return nil
		}
	}
}

func promoteThumbnail(req promotionRequest) error {
	replacedPathName := thumbnail.AsThumbnailName(req.filepath)
	parentPath := path.Dir(req.filepath)
	parentThumbnailName := thumbnail.AsThumbnailName(parentPath)
	parentThumbnailDir := thumbnail.ResolveThumbnailFolder(cache.ThumbnailsFolder, req.diskId, parentPath)
	resolvedParentThumbnailDir, err := parentThumbnailDir.Get()
	if err != nil {
		return err
	}
	originalDir, err := req.targetDirectory.Get()
	if err != nil {
		return err
	}

	parentThumbnailPath := path.Join(resolvedParentThumbnailDir, parentThumbnailName)
	existing, err := os.Stat(parentThumbnailPath)
	if err == nil && !isStale(existing.ModTime()) {
		// TODO: parent already exists, write test case to ensure promotion only happens once
		return nil
	}
	sourcePath := path.Join(originalDir, replacedPathName)
	err = copyFile(parentThumbnailPath, sourcePath)
	if err != nil {
		return err
	}

	logger.Debugf("Promoted thumbnail %s to directory %s", path.Base(req.filepath), path.Base(path.Dir(req.filepath)))
	return nil
}

func produceThumbnail(req thumbnailRequest) error {
	fpath := req.filepath
	diskId := req.disk.Id()
	tempPathFolder, err := cache.ThumbnailsTempFolder.Get()
	if err != nil {
		return err
	}

	replacedPathName := thumbnail.AsThumbnailName(fpath)
	tempOutputPath := path.Join(tempPathFolder, replacedPathName)
	sub := thumbnail.ResolveThumbnailFolder(cache.ThumbnailsFolder, diskId, fpath)
	thumbnailFolder := sub.Peek()

	target := path.Join(thumbnailFolder, replacedPathName)

	existingThumbnail, err := os.Stat(target)
	if err == nil && !isStale(existingThumbnail.ModTime()) {
		// thumbnail exists, and was newly generated, lets skip making it.
		return nil
	}

	ctx := nailers.NewNailerContext()
	ctx.Disk = req.disk
	ctx.FilePath = fpath
	ctx.TempOutputPath = tempOutputPath
	ctx.TargetDirectory = sub
	ctx.OutputName = replacedPathName
	desc := filetype.NewFileDescription(fpath)
	ftype, err := desc.FileType()
	if err != nil {
		return err
	}

	nailer := selectNailer(ftype)
	err = nailer.Generate(ctx)

	if err != nil {
		return err
	}

	if ctx.PromoteToParent {
		promotionThumbnailChannel <- promotionRequest{
			filepath:        fpath,
			diskId:          diskId,
			targetDirectory: ctx.TargetDirectory,
		}
	}

	return nil
}

func walkSingleDiskAndProduceThumbnails(ctx context.Context, disk d.Disk) {
	err := fs.WalkDir(disk.Fs(), ".", func(fpath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if fpath == "." {
			return nil
		}

		select {
		case <-ctx.Done():
			return nil
		default:
			slowThumbnailChannel <- thumbnailRequest{
				filepath: fpath,
				disk:     disk,
			}
			return nil
		}
	})

	if err != nil {
		logger.Warnf("Error when generating thumbnails: %s", err)
	}
}

func isRegularFile(d fs.DirEntry) bool {
	return d.Type().IsRegular()
}

func isDirectory(d fs.DirEntry) bool {
	return d.IsDir()
}

func hasNoThumbnail(filepath, diskId string) bool {
	thumbnailPath, err := thumbnail.BuildThumbnailPath(cache.ThumbnailsFolder, diskId, filepath)
	if err != nil {
		// In the context of this file, assume there is a thumbnail so we dont try to generate one.
		return false
	}

	_, err = os.Stat(thumbnailPath)
	return errors.Is(err, fs.ErrNotExist)
}

func RegisterNavigationEvent(disk d.Disk, dirPath string) error {
	// TODO: Now all files are attempted to get a thumbnail, but only a fraction
	// are interesting to attempt. E.g. *.txt files (unless mislabeled) will never
	// yield a thumbnail. Not acceptable
	diskFs := disk.Fs()
	entries, err := fs.ReadDir(diskFs, dirPath)
	if err != nil {
		return err
	}

	regulars := functional.Filter(isRegularFile, entries)
	diskId := disk.Id()
	for _, file := range regulars {
		fullPath := path.Join(dirPath, file.Name())
		if hasNoThumbnail(fullPath, diskId) {
			req := thumbnailRequest{
				disk:     disk,
				filepath: fullPath,
			}
			chanutil.TrySend(fastThumbnailChannel, req)
		}
	}

	dirs := functional.Filter(isDirectory, entries)
	for _, dir := range dirs {
		subDir := path.Join(dirPath, dir.Name())
		subDirEntries, err := fs.ReadDir(diskFs, subDir)
		if err != nil {
			continue
		}

		regulars := functional.Filter(isRegularFile, subDirEntries)
		for _, file := range regulars {
			fullPath := path.Join(subDir, file.Name())
			if hasNoThumbnail(fullPath, diskId) {
				req := thumbnailRequest{
					disk:     disk,
					filepath: fullPath,
				}
				chanutil.TrySend(slowThumbnailChannel, req)
			}
		}
	}
	return nil
}

func FindAndProduceThumbnails(ctx context.Context) {
	disks := disks.DiskStore.AllDisks()
	for _, disk := range disks {
		select {
		case <-ctx.Done():
			return
		default:
			walkSingleDiskAndProduceThumbnails(ctx, disk)
		}
	}
}
