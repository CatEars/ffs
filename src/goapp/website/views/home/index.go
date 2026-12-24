package home

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/lib/ffslog"
	"catears/ffs/lib/router"
	"net/http"
)

type homeDataFunc struct{}

type X struct {
	Files []string
}

func (*homeDataFunc) Register(router router.Router) {
	ffslog.Print("Importing data func for /home/")
	router.Inject("/home/", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			appmiddlewares.SetData(r, X{Files: []string{"ASDF", r.URL.Query().Get("path")}})
			next.ServeHTTP(w, r)
		})
	})
}

func init() {
	approutes.Routes = append(approutes.Routes, &homeDataFunc{})
}
