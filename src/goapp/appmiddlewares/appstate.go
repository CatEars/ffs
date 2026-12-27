package appmiddlewares

import (
	"bytes"
	"catears/ffs/lib/router"
	"compress/gzip"
	"context"
	"encoding/base64"
	"html/template"
	"net/http"
)

type AppTab struct {
	Name string
	Link string
}

type AppState struct {
	Tabs []AppTab
	Data template.HTML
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

func b64(val []byte) (string, error) {
	b, err := gzipBytes(val)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

func b64GzipOrEmpty(val []byte) string {
	b, err := b64(val)
	if err != nil {
		return ""
	}
	return b
}

func gzipBytes(raw []byte) ([]byte, error) {
	var out bytes.Buffer
	zw := gzip.NewWriter(&out)
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func SetData(r *http.Request, data []byte) {
	state := r.Context().Value(AppStateContextKey()).(*AppState)
	state.Data = template.HTML(b64GzipOrEmpty(data))
}
