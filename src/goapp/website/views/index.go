package views

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/appmiddlewares"
	"catears/ffs/goapp/config"
	"catears/ffs/lib/ffslog"
	"catears/ffs/lib/router"
	"net/http"
)

var logger = ffslog.NewLogger("website:root")

type autoLogonInDevMode struct{}

func (*autoLogonInDevMode) Register(appRouter router.Router) {
	if config.Config.DevMode() && config.Config.UsersFile() == "" {
		logger.Info("Bypassing logon screen since we are in DEV mode and no users are defined")
		appRouter.Inject("/",
			appmiddlewares.AsStoppingMiddleware(
				http.RedirectHandler("/api/user-logon/auto", http.StatusFound)))
	}
}

func init() {
	approutes.Routes = append(approutes.Routes, &autoLogonInDevMode{})
}
