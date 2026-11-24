package config

import (
	"catears/ffs/lib/assert"
	"os"
	"testing"
)

func TestEnvConfigBackend(t *testing.T) {
	env := NewEnvironmentVariableBackend()

	// When not set, nothing is found
	_, found := env.Get("/ThisDoesNotExist")
	assert.False(t, found)

	// When mapping exists, still nothing is found
	env.Link("/ThisDoesNotExist", "THIS_DOES_NOT_EXIST")
	_, found = env.Get("/ThisDoesNotExist")
	assert.False(t, found)

	os.Setenv("THIS_DOES_NOT_EXIST", "123")
	val, found := env.Get("/ThisDoesNotExist")
	assert.True(t, found)
	assert.Equal(t, val, "123")
}
