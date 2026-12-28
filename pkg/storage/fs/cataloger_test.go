package fs

import (
	"strings"
	"testing"

	"github.com/gomods/athens/pkg/paths"
	"github.com/gomods/athens/pkg/storage"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func TestCatalogPaginationAcrossModules(t *testing.T) {
	backend, err := NewStorage(t.TempDir(), afero.NewOsFs())
	require.NoError(t, err)
	ctx := t.Context()
	entries := []paths.AllPathParams{
		{Module: "example.com/a", Version: "v1.1.0"},
		{Module: "example.com/b", Version: "v1.0.0"},
	}
	for _, entry := range entries {
		require.NoError(t, backend.Save(ctx, entry.Module, entry.Version, nil, strings.NewReader(""), nil, nil))
	}

	catalog := backend.(storage.Cataloger)
	first, token, err := catalog.Catalog(ctx, "", 1)
	require.NoError(t, err)
	require.Equal(t, entries[:1], first)
	require.NotEmpty(t, token)

	second, _, err := catalog.Catalog(ctx, token, 1)
	require.NoError(t, err)
	require.Equal(t, entries[1:], second)
}
