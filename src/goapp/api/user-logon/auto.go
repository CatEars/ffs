package userlogon

import (
	approutes "catears/ffs/goapp/app-routes"
	"catears/ffs/goapp/config"
	"catears/ffs/lib/router"
	"net/http"
)

// NOTE: Strictly only enabled during DEV mode
type autoLogonHandler struct{}

func (self *autoLogonHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	attemptLogon("admin", "ffsadmin", w, r)
}

func (self *autoLogonHandler) Register(appRouter router.Router) {
	if config.Config.DevMode() {
		appRouter.Get("/api/user-logon/auto", self)
	}
}

func init() {
	approutes.Routes = append(approutes.Routes, &autoLogonHandler{})
}
