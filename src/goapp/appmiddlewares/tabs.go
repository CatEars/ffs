package appmiddlewares

import (
	"catears/ffs/goapp/config"
	"catears/ffs/goapp/resources"
	"catears/ffs/lib/middlewares"
	"catears/ffs/lib/router"
	"catears/ffs/lib/security"
	"net/http"
)

func checkTabClaim(claims []*security.Claim, c *security.Claim) bool {
	return resources.AppTabsResources.AnyHasAccess(c, claims...)
}

func buildUserTabs(r *http.Request) []AppTab {
	claims := middlewares.LookupClaims(r)
	tabs := []AppTab{}

	if checkTabClaim(claims, resources.CanSeeHomeTabClaim) {
		tabs = append(tabs, AppTab{
			Name: "Files",
			Link: "/home/",
		})
	}

	if checkTabClaim(claims, resources.CanSeeAdminTabClaim) {
		tabs = append(tabs, AppTab{
			Name: "Admin",
			Link: "/admin/",
		})
	}

	if config.Config.DevMode() {
		tabs = append(tabs, AppTab{
			Name: "Debug",
			Link: "/debug/",
		})
	}

	return tabs
}

var BuildAppTabsContext router.Middleware = func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appState := r.Context().Value(AppStateContextKey()).(*AppState)
		if appState != nil {
			appState.Tabs = buildUserTabs(r)
		}
		next.ServeHTTP(w, r)
	})
}
