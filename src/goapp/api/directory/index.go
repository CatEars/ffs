package directory

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/goapp/thumbnails"
	filetype "catears/ffs/lib/file-type"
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

type listDirectoryRouter struct{}

type listDirectoryResultEntry struct {
	Name        string    `json:"name"`
	IsFile      bool      `json:"isFile"`
	IsDirectory bool      `json:"isDirectory"`
	IsSymlink   bool      `json:"isSymlink"`
	FileType    string    `json:"fileType"`
	ImageSrc    string    `json:"imageSrc"`
	SvgIconName string    `json:"svgIconName"`
	Date        time.Time `json:"date"`
	Size        int64     `json:"size"`
}

func (self *listDirectoryRouter) Register(approuter router.Router) {
	r := approuter.With(
		appmiddlewares.CsrfProtect,
		appmiddlewares.RequireDisk(security.StandardAccess.Read()))

	r.Get("/api/directory", self)
}

func (*listDirectoryRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	disk, err := appmiddlewares.GetDiskFromRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	p := r.URL.Query().Get("path")
	// Note: `fs.ReadDir` does not accept "./" at the start
	// but e.g. "docs/sub/subsub" works
	p, _ = strings.CutPrefix(p, "./")
	if p == "" {
		p = "."
	}
	fsDisk := disk.Fs()
	res, err := fs.ReadDir(fsDisk, p)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// TODO: RegisterNavigationEvent is quite an expensive operation, lets make sure
	// we don't do it too often
	go thumbnails.RegisterNavigationEvent(disk, p)

	entries := make([]listDirectoryResultEntry, len(res))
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

		entries[idx] = listDirectoryResultEntry{
			Name:        v.Name(),
			IsFile:      fileInfo.Mode().IsRegular(),
			IsDirectory: fileInfo.Mode().IsDir(),
			IsSymlink:   false,
			FileType:    fileType,
			ImageSrc:    imageSrc,
			SvgIconName: svgIconName,
			Date:        fileInfo.ModTime(),
			Size:        fileInfo.Size(),
		}
	}

	router.JsonResponse(w, entries)
}

func init() {
	approutes.Routes = append(approutes.Routes, &listDirectoryRouter{})
}
