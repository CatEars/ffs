package home

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/goapp/thumbnails"
	"catears/ffs/lib/ffslog"
	filetype "catears/ffs/lib/file-type"
	"catears/ffs/lib/flobe"
	"catears/ffs/lib/router"
	"catears/ffs/lib/security"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type homeDataFunc struct{}

type listDirectoryEntry struct {
	Name        string
	IsFile      bool
	IsDirectory bool
	FileType    string
	ImageSrc    string
	SvgIconName string
	Date        time.Time
	Size        int64
}

func (l listDirectoryEntry) Define(encoder *flobe.Encoder) {
	encoder.DeclareString("name")
	encoder.DeclareBool("isFile")
	encoder.DeclareBool("isDirectory")
	encoder.DeclareString("fileType")
	encoder.DeclareString("imageSrc")
	encoder.DeclareString("svgIconName")
	encoder.DeclareInt64("date")
	encoder.DeclareInt64("size")
}

func (l listDirectoryEntry) Encode(encoder *flobe.Encoder) {
	encoder.PushString(l.Name)

	encoder.PushBool(l.IsFile)
	encoder.PushBool(l.IsDirectory)

	encoder.PushString(l.FileType)
	encoder.PushString(l.ImageSrc)
	encoder.PushString(l.SvgIconName)

	encoder.PushInt64(l.Date.UnixMilli())
	encoder.PushInt64(l.Size)
}

var logger ffslog.Logger = ffslog.NewLogger("website:home")

func injectDirectoryListing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		disk, err := appmiddlewares.GetDiskFromRequest(r)
		if err != nil {
			logger.Debug("Error on getting disk from request", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		p := r.URL.Query().Get("path")
		if p == "" {
			p = "."
		}

		p, _ = strings.CutPrefix(p, "./")
		fsDisk := disk.Fs()
		res, err := fs.ReadDir(fsDisk, p)

		if err != nil {
			logger.Debug("Error on reading disk from request", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// TODO: RegisterNavigationEvent is quite an expensive operation, lets make sure
		// we don't do it too often
		go thumbnails.RegisterNavigationEvent(disk, p)

		entries := make([]listDirectoryEntry, len(res))
		for idx := range len(res) {
			v := res[idx]
			fileInfo, err := v.Info()
			if err != nil {
				continue
			}

			desc := filetype.NewFileDescriptionFromFileInfo(fileInfo)

			fileType := "unidentified"
			svgIconName := "description"
			fullPath := path.Join(p, v.Name())
			imageSrc := fmt.Sprintf("/api/thumbnail?path=%s", url.QueryEscape(fullPath))
			if fileInfo.Mode().IsDir() {
				fileType = "directory"
				svgIconName = "folder"
			} else if desc.IsVideoFile {
				fileType = "video"
				svgIconName = "videocam"
			} else if desc.IsAudioFile {
				fileType = "sound"
				svgIconName = "music_note"
			} else if desc.IsImageFile {
				fileType = "image"
				svgIconName = "photo_camera"
			} else {
				imageSrc = ""
			}

			entries[idx] = listDirectoryEntry{
				Name:        v.Name(),
				IsFile:      fileInfo.Mode().IsRegular(),
				IsDirectory: fileInfo.Mode().IsDir(),
				FileType:    fileType,
				ImageSrc:    imageSrc,
				SvgIconName: svgIconName,
				Date:        fileInfo.ModTime(),
				Size:        fileInfo.Size(),
			}
		}

		b, err := flobe.EncodeArray(entries)
		if err != nil {
			logger.Debug("Error on encoding disk listing from request", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		appmiddlewares.SetData(r, b)
		next.ServeHTTP(w, r)
	})
}

func (*homeDataFunc) Register(router router.Router) {
	router.Inject("/home/",
		appmiddlewares.RequireDisk(security.StandardAccess.Read()),
		injectDirectoryListing)
}

func init() {
	approutes.Routes = append(approutes.Routes, &homeDataFunc{})
}
