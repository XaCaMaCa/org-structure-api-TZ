package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_ok(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x:y@localhost:1/db")
	t.Setenv("HTTP_ADDR", ":9999")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":9999", cfg.HTTPAddr)
	require.Contains(t, cfg.DatabaseURL, "postgres://")
}

func TestLoad_defaultAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x:y@localhost:1/db")
	t.Setenv("HTTP_ADDR", "")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.HTTPAddr)
}

func TestLoad_missingDSN(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	_, err := Load()
	require.Error(t, err)
}
