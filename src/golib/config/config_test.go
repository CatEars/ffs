package config

import (
	"catears/ffs/lib/assert"
	"testing"
)

func TestInMemoryConfigurationStore(t *testing.T) {
	store := NewDefaultStore()

	// Default: Empty store returns nothing
	_, found := store.Get("/")
	assert.False(t, found)

	// Once stored, returns same string
	store.Store("/", "TestString")
	val, found := store.Get("/")
	assert.True(t, found)
	assert.Equal(t, val, "TestString")

	// Can update with a new value
	store.Store("/", "TestString2")
	val, found = store.Get("/")
	assert.True(t, found)
	assert.Equal(t, val, "TestString2")

	// Can store other values and they are distinct
	store.Store("/other", "T")
	val, found = store.Get("/")
	assert.True(t, found)
	assert.Equal(t, val, "TestString2")
	val, found = store.Get("/other")
	assert.True(t, found)
	assert.Equal(t, val, "T")
}

func TestSubscribe(t *testing.T) {
	store := NewDefaultStore()

	recv_path := ""
	recv_val := ""
	store.Subscribe("/", func(store ConfigurationStore, path string, val any) {
		recv_path = path
		recv_val = val.(string)
	})

	// Can receive a single update
	store.Store("/", "T")
	assert.Equal(t, recv_path, "/")
	assert.Equal(t, recv_val, "T")

	// Can receive multiple updates
	store.Store("/", "T2")
	assert.Equal(t, recv_path, "/")
	assert.Equal(t, recv_val, "T2")

	// Uses prefix for matching subscription
	store.Store("/other", "T3")
	assert.Equal(t, recv_path, "/other")
	assert.Equal(t, recv_val, "T3")

	// Does not update when there is no prefix match
	store.Store("-", "T4")
	assert.Equal(t, recv_path, "/other")
	assert.Equal(t, recv_val, "T3")
}

func TestTypedSubscribe(t *testing.T) {
	store := NewDefaultStore()

	recv_path := ""
	recv_val := ""
	failed_value := []string{}

	TypedSubscribeWithSafeguard(store, "/", func(store ConfigurationStore, path string, val string) {
		recv_path = path
		recv_val = val
	}, func(store ConfigurationStore, path string, val any) {
		failed_value = val.([]string)
	})

	store.Store("/", "T")
	assert.Equal(t, recv_path, "/")
	assert.Equal(t, recv_val, "T")

	store.Store("/", []string{"T2"})
	assert.Equal(t, recv_path, "/")
	assert.Equal(t, recv_val, "T")
	assert.SequenceEqual(t, failed_value, []string{"T2"})
}
