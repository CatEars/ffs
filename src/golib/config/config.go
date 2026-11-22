package config

import (
	"strings"
	"sync"
)

// The format of a callback when a value is updated
type ConfigurationCallback func(store ConfigurationStore, path string, val any)

type ConfigurationBackend interface {
	Get(path string) (any, bool)
	Store(path string, value any)
}

type ConfigurationStore interface {
	ConfigurationBackend
	Subscribe(path string, f ConfigurationCallback)
}

type configurationListener struct {
	path string
	cb   ConfigurationCallback
}

type configurationStore struct {
	syncer    sync.RWMutex
	listeners []configurationListener
	backend   ConfigurationBackend
}

func (store *configurationStore) Subscribe(path string, f ConfigurationCallback) {
	store.listeners = append(store.listeners, configurationListener{
		path: path,
		cb:   f,
	})
}

func doNothing(store ConfigurationStore, path string, val any) {
	// Intentionally left empty
}

func TypedSubscribe[T any](store ConfigurationStore, path string, f func(store ConfigurationStore, path string, val T)) {
	TypedSubscribeWithSafeguard(store, path, f, doNothing)
}

func TypedSubscribeWithSafeguard[T any](store ConfigurationStore, path string, f func(store ConfigurationStore, path string, val T), onfail ConfigurationCallback) {
	store.Subscribe(path, func(store ConfigurationStore, path string, val any) {
		v, converted := val.(T)
		if converted {
			f(store, path, v)
		} else {
			onfail(store, path, val)
		}
	})
}

func (store *configurationStore) Get(path string) (any, bool) {
	store.syncer.RLock()
	defer store.syncer.RUnlock()
	return store.backend.Get(path)
}

func (store *configurationStore) Store(path string, value any) {
	store.syncer.Lock()
	defer store.syncer.Unlock()
	store.backend.Store(path, value)
	// TODO: Use a Trie or similar for faster string prefix matching
	for _, listener := range store.listeners {
		if strings.HasPrefix(path, listener.path) {
			listener.cb(store, path, value)
		}
	}
}

type inMemoryBackend struct {
	storage map[string]any
}

func (backend *inMemoryBackend) Get(path string) (any, bool) {
	val, found := backend.storage[path]
	return val, found
}

func (backend *inMemoryBackend) Store(path string, value any) {
	backend.storage[path] = value
}

func NewInMemoryBackend() ConfigurationBackend {
	return &inMemoryBackend{
		storage: make(map[string]any),
	}
}

func NewStore(backend ConfigurationBackend) ConfigurationStore {
	return &configurationStore{
		syncer:    sync.RWMutex{},
		listeners: make([]configurationListener, 0),
		backend:   backend,
	}
}

func NewDefaultStore() ConfigurationStore {
	return NewStore(NewInMemoryBackend())
}
