package secure

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Source retrieves secret values by key (for example from environment variables,
// mounted secret files, or an in-memory map loaded from a secret manager).
type Source interface {
	Get(key string) (Secret, bool, error)
}

// Required reads a secret by key and returns an error if it is missing or empty.
func Required(src Source, key string) (Secret, error) {
	if src == nil {
		return "", errors.New(key + " is not set")
	}
	v, ok, err := src.Get(key)
	if err != nil {
		return "", err
	}
	if !ok || v.IsEmpty() {
		return "", errors.New(key + " is not set")
	}
	return v, nil
}

// Optional reads a secret by key, returning an empty Secret when not set.
func Optional(src Source, key string) (Secret, error) {
	if src == nil {
		return "", nil
	}
	v, ok, err := src.Get(key)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	return v, nil
}

// EnvSource reads secrets from the process environment.
// For a key NAME it first checks NAME_FILE (reading and trimming trailing CR/LF
// from the referenced file, suitable for mounted Kubernetes/Docker secrets) and
// falls back to NAME.
func EnvSource() Source {
	return EnvSourceWith(os.Getenv)
}

// EnvSourceWith is like EnvSource but uses a custom environment lookup function.
func EnvSourceWith(lookup func(string) string) Source {
	if lookup == nil {
		lookup = os.Getenv
	}
	return envSource{lookup: lookup}
}

type envSource struct {
	lookup func(string) string
}

func (s envSource) Get(key string) (Secret, bool, error) {
	fileKey := key + "_FILE"
	if path := s.lookup(fileKey); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", false, fmt.Errorf("%s: %w", fileKey, err)
		}
		val := strings.TrimRight(string(raw), "\r\n")
		if val == "" {
			return "", false, fmt.Errorf("%s: file %q is empty", fileKey, path)
		}
		return Secret(val), true, nil
	}

	if v := s.lookup(key); v != "" {
		return Secret(v), true, nil
	}
	return "", false, nil
}

// MapSource returns an in-memory Source backed by a copy of values.
// Empty values are treated as unset.
func MapSource(values map[string]string) Source {
	copied := make(map[string]Secret, len(values))
	for k, v := range values {
		if v != "" {
			copied[k] = Secret(v)
		}
	}
	return mapSource(copied)
}

type mapSource map[string]Secret

func (m mapSource) Get(key string) (Secret, bool, error) {
	v, ok := m[key]
	if !ok || v.IsEmpty() {
		return "", false, nil
	}
	return v, true, nil
}

// Chain returns a Source that queries sources in order and returns the first
// found value. Any error stops resolution immediately.
func Chain(sources ...Source) Source {
	filtered := make([]Source, 0, len(sources))
	for _, s := range sources {
		if s != nil {
			filtered = append(filtered, s)
		}
	}
	return chainSource(filtered)
}

type chainSource []Source

func (c chainSource) Get(key string) (Secret, bool, error) {
	for _, src := range c {
		v, ok, err := src.Get(key)
		if err != nil {
			return "", false, err
		}
		if ok && !v.IsEmpty() {
			return v, true, nil
		}
	}
	return "", false, nil
}
