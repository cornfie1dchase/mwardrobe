package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

// SecretStore persists small sensitive values such as AI API keys.
type SecretStore interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
	BackendName() string
}

// MyGoSecretStore prefers the OS credential manager via mygo.Secrets and falls back to
// a 0600 file inside dataDir only where the OS provides no credential store.
type MyGoSecretStore struct {
	fallbackDir string
}

func NewMyGoSecretStore(fallbackDir string) *MyGoSecretStore {
	return &MyGoSecretStore{fallbackDir: fallbackDir}
}

func (m *MyGoSecretStore) fallbackPath(key string) string {
	safe := strings.ReplaceAll(key, "/", "_")
	return filepath.Join(m.fallbackDir, ".secret-"+safe)
}

func (m *MyGoSecretStore) Get(key string) (string, error) {
	b, err := mygo.Secrets.Get(key)
	if err == nil {
		return string(b), nil
	}
	if errors.Is(err, mygo.ErrSecretNotFound) {
		return m.readFallback(key)
	}
	if errors.Is(err, errors.ErrUnsupported) {
		return m.readFallback(key)
	}
	// Fallback if keychain is locked or unavailable in non-packaged mode.
	if v, ferr := m.readFallback(key); ferr == nil && v != "" {
		return v, nil
	}
	return "", err
}

func (m *MyGoSecretStore) Set(key, value string) error {
	if err := mygo.Secrets.Set(key, []byte(value)); err == nil {
		_ = os.Remove(m.fallbackPath(key))
		return nil
	}
	if m.fallbackDir == "" {
		return errors.New("credential store unavailable")
	}
	return os.WriteFile(m.fallbackPath(key), []byte(value), 0o600)
}

func (m *MyGoSecretStore) Delete(key string) error {
	_ = mygo.Secrets.Delete(key)
	if m.fallbackDir != "" {
		_ = os.Remove(m.fallbackPath(key))
	}
	return nil
}

func (m *MyGoSecretStore) BackendName() string {
	return "系统钥匙串 (mygo.Secrets)"
}

func (m *MyGoSecretStore) readFallback(key string) (string, error) {
	if m.fallbackDir == "" {
		return "", nil
	}
	b, err := os.ReadFile(m.fallbackPath(key))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSpace(string(b)), err
}

// MemorySecretStore is used in tests and headless web preview mode.
type MemorySecretStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemorySecretStore() *MemorySecretStore {
	return &MemorySecretStore{data: map[string]string{}}
}

func (m *MemorySecretStore) Get(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[key], nil
}

func (m *MemorySecretStore) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
	return nil
}

func (m *MemorySecretStore) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func (m *MemorySecretStore) BackendName() string {
	return "内存/预览模式"
}

func maskSecret(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "••••" + s[max(0, len(s)-2):]
	}
	return s[:4] + "••••••" + s[len(s)-4:]
}
