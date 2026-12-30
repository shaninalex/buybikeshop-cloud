package secure_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"buybikeshop/libs/go/secure"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretRedaction(t *testing.T) {
	const raw = "super-secret-password"
	s := secure.Secret(raw)

	assert.False(t, s.IsEmpty())
	assert.True(t, secure.Secret("").IsEmpty())
	assert.Equal(t, raw, s.Reveal())

	assert.Equal(t, "[REDACTED]", s.String())
	assert.Equal(t, "[REDACTED]", fmt.Sprintf("%s", s))
	assert.Equal(t, "[REDACTED]", fmt.Sprintf("%v", s))
	assert.Equal(t, "[REDACTED]", fmt.Sprintf("%#v", s))

	text, err := s.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, "[REDACTED]", string(text))

	payload, err := json.Marshal(struct {
		Password secure.Secret `json:"password"`
	}{Password: s})
	require.NoError(t, err)
	assert.Equal(t, `{"password":"[REDACTED]"}`, string(payload))

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, nil))
	logger.Info("loaded", "password", s)
	assert.NotContains(t, logBuf.String(), raw)
	assert.Contains(t, logBuf.String(), "[REDACTED]")
}

func TestEnvSource(t *testing.T) {
	t.Run("reads plain env variable", func(t *testing.T) {
		src := secure.EnvSourceWith(func(k string) string {
			if k == "DB_URL" {
				return "postgres://secret"
			}
			return ""
		})

		v, err := secure.Required(src, "DB_URL")
		require.NoError(t, err)
		assert.Equal(t, "postgres://secret", v.Reveal())
	})

	t.Run("prefers _FILE over plain env and trims trailing newlines", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "db_url")
		require.NoError(t, os.WriteFile(filePath, []byte("postgres://from-file\r\n"), 0o600))

		src := secure.EnvSourceWith(func(k string) string {
			switch k {
			case "DB_URL_FILE":
				return filePath
			case "DB_URL":
				return "postgres://from-env"
			default:
				return ""
			}
		})

		v, err := secure.Required(src, "DB_URL")
		require.NoError(t, err)
		assert.Equal(t, "postgres://from-file", v.Reveal())
	})

	t.Run("fails when _FILE points to missing file", func(t *testing.T) {
		src := secure.EnvSourceWith(func(k string) string {
			if k == "DB_URL_FILE" {
				return filepath.Join(t.TempDir(), "does-not-exist")
			}
			return ""
		})

		_, err := secure.Required(src, "DB_URL")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "DB_URL_FILE")
	})

	t.Run("fails when _FILE is empty", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "empty")
		require.NoError(t, os.WriteFile(filePath, []byte("\n"), 0o600))

		src := secure.EnvSourceWith(func(k string) string {
			if k == "DB_URL_FILE" {
				return filePath
			}
			return ""
		})

		_, err := secure.Required(src, "DB_URL")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty")
	})

	t.Run("returns missing error for required and empty for optional", func(t *testing.T) {
		src := secure.EnvSourceWith(func(string) string { return "" })

		_, err := secure.Required(src, "MISSING_KEY")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "MISSING_KEY")

		v, err := secure.Optional(src, "MISSING_KEY")
		require.NoError(t, err)
		assert.True(t, v.IsEmpty())
	})
}

func TestMapAndChainSource(t *testing.T) {
	primary := secure.MapSource(map[string]string{
		"DATABASE_URL": "postgres://vault-value",
		"EMPTY":        "",
	})
	fallback := secure.MapSource(map[string]string{
		"DATABASE_URL": "postgres://env-value",
		"STRIPE_KEY":   "sk_test_123",
	})

	chained := secure.Chain(nil, primary, fallback)

	dbURL, err := secure.Required(chained, "DATABASE_URL")
	require.NoError(t, err)
	assert.Equal(t, "postgres://vault-value", dbURL.Reveal())

	stripeKey, err := secure.Required(chained, "STRIPE_KEY")
	require.NoError(t, err)
	assert.Equal(t, "sk_test_123", stripeKey.Reveal())

	empty, err := secure.Optional(chained, "EMPTY")
	require.NoError(t, err)
	assert.True(t, empty.IsEmpty())
}
