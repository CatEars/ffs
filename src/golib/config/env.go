package config

import "os"

type EnvConfigBackend struct {
	links map[string]string
}

func (env *EnvConfigBackend) Get(path string) (any, bool) {
	linked, found := env.links[path]
	if !found {
		return nil, false
	}
	return os.LookupEnv(linked)
}

func (env *EnvConfigBackend) Store(path string, value any) {
	// Does not support storing in environment variables
}

func (env *EnvConfigBackend) Link(path, envName string) {
	env.links[path] = envName
}

func NewEnvironmentVariableBackend() *EnvConfigBackend {
	return &EnvConfigBackend{
		links: make(map[string]string),
	}
}

var _ ConfigurationBackend = &EnvConfigBackend{}
