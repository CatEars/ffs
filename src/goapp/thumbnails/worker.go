package thumbnails

import (
	"catears/ffs/goapp/cache"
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

// TODO: Stale and obosolete distinction. Does it matter anymore?
var isOldThumbnailDuration time.Duration = time.Hour * 24 * 7 * 2
var isObsoleteThumbnailDuration time.Duration = isOldThumbnailDuration + time.Hour*24

func isStale(t time.Time) bool {
	return t.Before(time.Now().Add(-isOldThumbnailDuration))
}

func isStaleAndObsolete(t time.Time) bool {
	return t.Before(time.Now().Add(-isObsoleteThumbnailDuration))
}

// Copies a file and overwrites the destination file if it exists
func copyFile(destination, source string) error {
	os.Remove(destination)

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

// TODO: Fix all these worker threads into something more overviewable
func PromotionThumbnailWorkerThread(ctx context.Context) error {
	doneChan := ctx.Done()
	for {
		select {
		case <-doneChan:
			return nil
		case req := <-promotionThumbnailChannel:
			if chanutil.IsDone(doneChan) {
				return nil
			}
			err := promoteThumbnail(req)
			if err != nil {
				return err
			}

		}

	}
}

func FastThumbnailWorkerThread(ctx context.Context) error {
	doneChan := ctx.Done()
	for {
		select {
		case <-doneChan:
			return nil
		case req := <-fastThumbnailChannel:
			if chanutil.IsDone(doneChan) {
				return nil
			}
			err := produceThumbnail(req)
			if err != nil {
				return err
			}
		}
	}
}

func SlowThumbnailWorkerThread(ctx context.Context) error {
	doneChan := ctx.Done()
	// Prioritize doneChan and prioritized channel over normal channel
	maxLoops := 1000
	for i := 0; i < maxLoops; i++ {
		select {
		case <-doneChan:
			return nil
		case req := <-fastThumbnailChannel:
			if chanutil.IsDone(doneChan) {
				return nil
			}
			err := produceThumbnail(req)
			if err != nil {
				return err
			}
		default:
			select {
			case <-doneChan:
				return nil
			case req := <-fastThumbnailChannel:
				if chanutil.IsDone(doneChan) {
					return nil
				}
				err := produceThumbnail(req)
				if err != nil {
					return err
				}
			case req := <-slowThumbnailChannel:
				if chanutil.IsDone(doneChan) {
					return nil
				}
				err := produceThumbnail(req)
				if err != nil {
					return err
				}
			case <-time.After(time.Second * 5):
				// Intentionally left empty
			}
		}
	}
	return nil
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

func isThumbnailable(filepath string) bool {
	desc := filetype.NewFileDescription(filepath)
	ftype, err := desc.FileType()
	return err == nil && ftype != filetype.Undefined
}

func RegisterNavigationEvent(disk d.Disk, dirPath string) error {
	diskFs := disk.Fs()
	entries, err := fs.ReadDir(diskFs, dirPath)
	if err != nil {
		return err
	}

	regulars := functional.Filter(isRegularFile, entries)

	diskId := disk.Id()
	for file := range regulars {
		fullPath := path.Join(dirPath, file.Name())
		if (file.IsDir() || isThumbnailable(fullPath)) && hasNoThumbnail(fullPath, diskId) {
			ffslog.Print("Pushed", fullPath, "to fast thumbnail channel")
			req := thumbnailRequest{
				disk:     disk,
				filepath: fullPath,
			}
			chanutil.TrySend(fastThumbnailChannel, req)
		}
	}

	dirs := functional.Filter(isDirectory, entries)
	for dir := range dirs {
		subDir := path.Join(dirPath, dir.Name())
		subDirEntries, err := fs.ReadDir(diskFs, subDir)
		if err != nil {
			continue
		}

		regulars := functional.Filter(isRegularFile, subDirEntries)
		for file := range regulars {
			fullPath := path.Join(subDir, file.Name())
			if (file.IsDir() || isThumbnailable(fullPath)) && hasNoThumbnail(fullPath, diskId) {
				ffslog.Print("Pushed", fullPath, "to slow thumbnail channel")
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
