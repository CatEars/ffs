package appmiddlewares

import (
	"catears/ffs/lib/router"
	"context"
	"encoding/base64"
	json "encoding/json/v2"
	"net/http"
)

type AppTab struct {
	Name string
	Link string
}

type AppState struct {
	Tabs []AppTab
	Data any
}

type appStateKey string

func AppStateContextKey() appStateKey {
	return appStateKey("appstatekey")
}

func NewAppState() *AppState {
	return &AppState{
		Tabs: []AppTab{},
		Data: "",
	}
}

var InitializeAppStateContext router.Middleware = func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), AppStateContextKey(), NewAppState())))
	})
}

func b64j(val any) (string, error) {
	s, err := json.Marshal(val)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString([]byte(s)), nil
}

func b64jOrEmpty(val any) string {
	b, err := b64j(val)
	if err != nil {
		return ""
	}
	return b
}

func SetData(r *http.Request, data any) {
	state := r.Context().Value(AppStateContextKey()).(*AppState)
	state.Data = b64jOrEmpty(data)
}

func DataFunc(dataBuilder func(r *http.Request) any) router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
			SetData(r, dataBuilder(r))
			next.ServeHTTP(w, r)
		})
	}
}
