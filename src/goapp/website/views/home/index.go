package home

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/lib/router"
	"net/http"
)

type homeDataFunc struct{}

type X struct {
	Files []string
}

func (*homeDataFunc) Register(router router.Router) {
	router.Inject("/home/", appmiddlewares.DataFunc(func(r *http.Request) any {
		return X{Files: []string{"ASDF2", r.URL.Query().Get("path")}}
	}))
}

func init() {
	approutes.Routes = append(approutes.Routes, &homeDataFunc{})
}
