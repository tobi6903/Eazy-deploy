package proxy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBaseHost(t *testing.T) {
	for domain, want := range map[string]string{
		"":                 "",
		"localhost":        "localhost",
		"localhost:8000":   "localhost",
		"apps.example.com": "apps.example.com",
	} {
		t.Setenv("BASE_DOMAIN", domain)
		require.Equal(t, want, BaseHost(), domain)
	}
}
