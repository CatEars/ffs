package approutes

import (
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/goapp/config"
	"catears/ffs/lib/ffslog"
	"catears/ffs/lib/microphone"
	"catears/ffs/lib/middlewares"
	"catears/ffs/lib/router"
	"encoding/base64"
	json "encoding/json/v2"
	"io/fs"
	"net/http"
	"regexp"
)

type FfsRoute interface {
	Register(router.Router)
}

var Routes []FfsRoute = []FfsRoute{}
var DataFuncs map[string]func(w http.ResponseWriter, r *http.Request) any = make(map[string]func(w http.ResponseWriter, r *http.Request) any)

func buildMicrophone(websiteContent fs.FS) (*microphone.Microphone, error) {
	ct, err := fs.Sub(websiteContent, "website")

	if err != nil {
		return nil, err
	}

	return microphone.New(ct)
}

func addStaticRoutes(appRoutes router.Router, mcr *microphone.Microphone) error {
	return fs.WalkDir(mcr.StaticFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.Type().IsRegular() {
			appRoutes.Get("/static/"+path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.ServeFileFS(w, r, mcr.StaticFiles, path)
			}))
		}

		return nil
	})
}

func empty(w http.ResponseWriter, r *http.Request) any {
	ffslog.Print("empty called")

	return ""
}

func b64jOrEmpty(val any) string {
	b, err := b64j(val)
	if err != nil {
		return ""
	}
	return b
}

func addTemplateRoutes(appRoutes router.Router, mcr *microphone.Microphone) {
	for viewName := range mcr.Views {
		ffslog.Print("VIEW ", viewName)
		dataFunc, ok := DataFuncs[viewName]
		if !ok {
			dataFunc = empty
		}
		appRoutes.Get("/"+viewName, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data := r.Context().Value(appmiddlewares.AppStateContextKey()).(*appmiddlewares.AppState)
			data.Data = b64jOrEmpty(dataFunc(w, r))
			err := mcr.ExecuteTemplate(w, viewName, data)
			if err != nil {
				ffslog.Warn("Error when executing template ", viewName, err)
				w.WriteHeader(http.StatusInternalServerError)
			}
		}))
	}
}

func b64j(val any) (string, error) {
	ffslog.Print("b64j valled", val)
	s, err := json.Marshal(val)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString([]byte(s)), nil
}

type Fs struct {
	Files []string
}

func BuildAppRouter(websiteContent fs.FS) router.Router {
	appmiddlewares.BuildMiddlewares()
	mcr, err := buildMicrophone(websiteContent)
	if err != nil {
		panic(err)
	}
	if config.Config.DevMode() {
		mcr.AlwaysReload = true
	}

	var appRoutes = router.NewRouter()
	err = addStaticRoutes(appRoutes, mcr)
	if err != nil {
		panic(err)
	}

	reg := regexp.MustCompile("/api/thumbnail$")
	appRoutes.Use(middlewares.BuildRequestLoggingMiddleware(reg))
	appRoutes.Use(appmiddlewares.UserLookup)
	appRoutes.Use(appmiddlewares.InitializeAppStateContext)

	for _, route := range Routes {
		route.Register(appRoutes)
	}

	appRoutes.Use(appmiddlewares.BuildAppTabsContext)
	DataFuncs["home/"] = func(w http.ResponseWriter, r *http.Request) any {
		ffslog.Print("data func called")
		return Fs{
			Files: []string{"QWERTY", "ASDF", "WASD", r.URL.Query().Get("path")},
		}
	}
	for view := range DataFuncs {
		_, ok := mcr.Views[view]
		if !ok {
			ffslog.Warnf("TODO: Error me... Data func registered for %s, but that is not a valid view", view)
		}
	}
	addTemplateRoutes(appRoutes, mcr)
	return appRoutes
}
