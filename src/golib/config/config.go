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
	syncer    sync.Mutex
	listeners []configurationListener
	backend   ConfigurationBackend
}

func (store *configurationStore) Subscribe(path string, f ConfigurationCallback) {
	store.listeners = append(store.listeners, configurationListener{
		path: path,
		cb:   f,
	})
}

func (store *configurationStore) Get(path string) (any, bool) {
	// TODO: Investigate if multiple threads accessing the same configuration
	// when only the `Store` method is serialized can cause problems apart from stale data
	return store.Get(path)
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
		syncer:    sync.Mutex{},
		listeners: make([]configurationListener, 0),
		backend:   backend,
	}
}

func NewDefaultStore() ConfigurationStore {
	return NewStore(NewInMemoryBackend())
}
