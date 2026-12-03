package nailers

import (
	"catears/ffs/lib/autofolder"
	"catears/ffs/lib/disks"
	"catears/ffs/lib/ffslog"
	"catears/ffs/lib/functional"
	"io/fs"
	"os"
	"path"
)

type NailerContext struct {
	Disk            disks.Disk
	FilePath        string
	TempOutputPath  string
	TargetDirectory autofolder.AutoFolder
	OutputName      string
	PromoteToParent bool
}

var logger = ffslog.FindOrCreateLogger("Thumbnail")

var imageExtensionChecker = newExtensionChecker(ImageExtNames)
var videoExtensionChecker = newExtensionChecker(VideoExtNames)
var audioExtensionChecker = newExtensionChecker(AudioExtNames)

func fsEntryToName(entry fs.DirEntry) string {
	return entry.Name()
}

func (ctx *NailerContext) Success() error {
	// TODO: This algorithm is inspired from the old `deno` code, but it fails
	// to consider when a folder changes files, which can lead to stale thumbnails.
	// We need a good way to display thumbnails for directories that can handle these types of updates
	outputFolder, err := ctx.TargetDirectory.Get()
	if err != nil {
		return err
	}

	outputPath := path.Join(outputFolder, ctx.OutputName)
	err = os.Rename(ctx.TempOutputPath, outputPath)
	if err != nil {
		return err
	}

	logger.Debugf("Created thumbnail for %s", path.Base(ctx.FilePath))
	entries, err := fs.ReadDir(ctx.Disk.Fs(), path.Dir(ctx.FilePath))
	if err != nil {
		return err
	}

	names := functional.Map(fsEntryToName, entries)
	videoFiles := functional.Filter(videoExtensionChecker.MatchesAny, names)
	imageFiles := functional.Filter(imageExtensionChecker.MatchesAny, names)
	audioFiles := functional.Filter(audioExtensionChecker.MatchesAny, names)
	basePath := path.Base(ctx.FilePath)
	if res, ok := functional.Single(videoFiles); ok && res == basePath {
		ctx.PromoteToParent = true
	} else if res, ok := functional.Single(imageFiles); ok && res == basePath {
		ctx.PromoteToParent = true
	} else if functional.Has(basePath, audioFiles) {
		ctx.PromoteToParent = true
	}

	return nil
}

func NewNailerContext() *NailerContext {
	return &NailerContext{
		PromoteToParent: false,
	}
}

type Nailer interface {
	Generate(ctx *NailerContext) error
}
