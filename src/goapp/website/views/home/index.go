package home

import (
	"bytes"
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/goapp/thumbnails"
	"catears/ffs/lib/bonkcoding"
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

type homeDataFunc struct{}

type X struct {
	Files []string
}

type listDirectoryResultEntry struct {
	Name        string    `json:"name"`
	IsFile      bool      `json:"isFile"`
	IsDirectory bool      `json:"isDirectory"`
	FileType    string    `json:"fileType"`
	ImageSrc    string    `json:"imageSrc"`
	SvgIconName string    `json:"svgIconName"`
	Date        time.Time `json:"date"`
	Size        int64     `json:"size"`
}

func (l listDirectoryResultEntry) Define(b *bonkcoding.Bonkcoder) {
	b.DeclareString("name")
	b.DeclareBool("isFile")
	b.DeclareBool("isDirectory")
	b.DeclareString("fileType")
	b.DeclareString("imageSrc")
	b.DeclareString("svgIconName")
	b.DeclareInt64("date")
	b.DeclareInt64("size")
}

func (l listDirectoryResultEntry) Encode(b *bonkcoding.Bonkcoder) {
	b.PushString(l.Name)

	b.PushBool(l.IsFile)
	b.PushBool(l.IsDirectory)

	b.PushString(l.FileType)
	b.PushString(l.ImageSrc)
	b.PushString(l.SvgIconName)

	b.PushInt64(l.Date.UnixMilli())
	b.PushInt64(l.Size)
}

func (*homeDataFunc) Register(router router.Router) {
	router.Inject("/home/",
		appmiddlewares.RequireDisk(security.StandardAccess.Read()),
		appmiddlewares.DataFunc(func(r *http.Request) any {
			disk, err := appmiddlewares.GetDiskFromRequest(r)
			if err != nil {
				// TODO: Better error handling for a data func that may error?
				return ""
			}

			p := r.URL.Query().Get("path")
			if p == "" {
				p = "."
			}

			p, _ = strings.CutPrefix(p, "./")
			fsDisk := disk.Fs()
			res, err := fs.ReadDir(fsDisk, p)

			if err != nil {
				// TODO: Handle error
				return ""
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
					FileType:    fileType,
					ImageSrc:    imageSrc,
					SvgIconName: svgIconName,
					Date:        fileInfo.ModTime(),
					Size:        fileInfo.Size(),
				}
			}

			var buffer bytes.Buffer
			bonkcoding.EncodeArray(&buffer, entries)
			return buffer.Bytes()
		}))
}

func init() {
	approutes.Routes = append(approutes.Routes, &homeDataFunc{})
}
