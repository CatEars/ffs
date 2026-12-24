package appmiddlewares

import (
	"bytes"
	"catears/ffs/lib/ffslog"
	"catears/ffs/lib/router"
	"compress/gzip"
	"context"
	"encoding/base64"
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
	/*
		s, err := json.Marshal(val)
		if err != nil {
			return "", err
		}
	*/
	ffslog.Print("pregzip val is len ", len(val.([]byte)))
	ffslog.Print("WHAT ", val.([]byte)[:100])
	b, err := gzipMe(val.([]byte))
	if err != nil {
		return "", err
	}
	ffslog.Print("WHAT ", len(b), b[:100])

	return base64.StdEncoding.EncodeToString(b), nil
}

func b64jOrEmpty(val any) string {
	b, err := b64j(val)
	if err != nil {
		return ""
	}
	return b
}

func gzipMe(raw []byte) ([]byte, error) {
	var out bytes.Buffer
	zw, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func SetData(r *http.Request, data any) {
	state := r.Context().Value(AppStateContextKey()).(*AppState)
	state.Data = b64jOrEmpty(data)
	ffslog.Print("DATA LEN IS ", len(state.Data.(string)))
}

func DataFunc(dataBuilder func(r *http.Request) any) router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ffslog.Print("CALLING DATA BUILDER")
			SetData(r, dataBuilder(r))
			next.ServeHTTP(w, r)
		})
	}
}
