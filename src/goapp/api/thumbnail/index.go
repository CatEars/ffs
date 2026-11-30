package thumbnail

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/goapp/cache"
	"catears/ffs/goapp/thumbnails"
	"catears/ffs/lib/router"
	"catears/ffs/lib/security"
	"catears/ffs/lib/thumbnail"
	"net/http"
	"os"
	"path"
	"time"
)

type thumbnailRouter struct{}

func (self *thumbnailRouter) Register(approuter router.Router) {
	r := approuter.With(appmiddlewares.RequireDisk(security.StandardAccess.Write()))

	r.Get("/api/thumbnail", self)
}

func (*thumbnailRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	disk, err := appmiddlewares.GetDiskFromRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// TODO: Create test for prioritized thumbnails
	thumbnails.PrioritizeThumbnail(disk, filePath)
	thumbnailName := thumbnail.AsThumbnailName(filePath)
	resolvedFolder := thumbnail.ResolveThumbnailFolder(cache.ThumbnailsFolder, disk.Id(), filePath)

	_, err = os.Stat(resolvedFolder.Peek())
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	subFolder, err := resolvedFolder.Get()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "image/webp")
	thumbnailPath := path.Join(subFolder, thumbnailName)
	defer updateModtime(thumbnailPath)
	http.ServeFile(w, r, thumbnailPath)
}

func updateModtime(thumbnailPath string) {
	t := time.Now()
	os.Chtimes(thumbnailPath, t, t)
}

func init() {
	approutes.Routes = append(approutes.Routes, &thumbnailRouter{})
}
