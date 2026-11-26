// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package fiber

import (
	"fmt"
	"sync"
)

// State is a key/value store that lives as long as the application.
//
// It is reachable from every handler through Ctx.App().State() and is meant
// for dependencies and configuration an application wants to share between
// handlers, as opposed to Ctx.Locals, which is scoped to a single request.
type State struct {
	dependencies sync.Map
}

// NewState creates a new instance of an application State.
func NewState() *State {
	return &State{
		dependencies: sync.Map{},
	}
}

// Set sets a key/value pair in the State.
func (s *State) Set(key string, value any) {
	s.dependencies.Store(key, value)
}

// Get retrieves a value from the State.
func (s *State) Get(key string) (any, bool) {
	return s.dependencies.Load(key)
}

// MustGet retrieves a value from the State and panics when the key is absent.
func (s *State) MustGet(key string) any {
	if dep, ok := s.Get(key); ok {
		return dep
	}

	panic("state: dependency with key \"" + key + "\" not found")
}

// Has reports whether the State holds a value for key.
func (s *State) Has(key string) bool {
	_, ok := s.Get(key)
	return ok
}

// Delete removes a key from the State.
func (s *State) Delete(key string) {
	s.dependencies.Delete(key)
}

// Reset removes every key from the State.
func (s *State) Reset() {
	s.dependencies.Clear()
}

// Keys returns the keys currently held by the State. The order is undefined.
func (s *State) Keys() []string {
	keys := make([]string, 0)
	s.dependencies.Range(func(key, _ any) bool {
		keyStr, ok := key.(string)
		if !ok {
			return true
		}

		keys = append(keys, keyStr)
		return true
	})

	return keys
}

// Len returns the number of keys held by the State.
func (s *State) Len() int {
	length := 0
	s.dependencies.Range(func(_, _ any) bool {
		length++
		return true
	})

	return length
}

// GetState retrieves a value from the State and asserts it to type T.
func GetState[T any](s *State, key string) (T, bool) {
	dep, ok := s.Get(key)

	if ok {
		depT, okCast := dep.(T)
		return depT, okCast
	}

	var zero T
	return zero, false
}

// MustGetState retrieves a value from the State and asserts it to type T,
// panicking when the key is absent or holds another type.
func MustGetState[T any](s *State, key string) T {
	dep, ok := GetState[T](s, key)
	if !ok {
		panic(fmt.Errorf("state: failed to get dependency %q as type %T", key, *new(T)))
	}

	return dep
}

// GetStateWithDefault retrieves a value from the State as type T, falling back
// to defaultVal when the key is absent or holds another type.
func GetStateWithDefault[T any](s *State, key string, defaultVal T) T {
	dep, ok := GetState[T](s, key)
	if !ok {
		return defaultVal
	}

	return dep
}

// GetString retrieves a string value from the State.
func (s *State) GetString(key string) (string, bool) {
	return GetState[string](s, key)
}

// GetInt retrieves an int value from the State.
func (s *State) GetInt(key string) (int, bool) {
	return GetState[int](s, key)
}

// GetBool retrieves a bool value from the State.
func (s *State) GetBool(key string) (bool, bool) { //nolint:revive // two bools is the (value, ok) idiom
	return GetState[bool](s, key)
}

// GetFloat64 retrieves a float64 value from the State.
func (s *State) GetFloat64(key string) (float64, bool) {
	return GetState[float64](s, key)
}

// GetUint retrieves a uint value from the State.
func (s *State) GetUint(key string) (uint, bool) {
	return GetState[uint](s, key)
}
