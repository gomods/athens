package fs

import (
	"bytes"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/gomods/athens/pkg/errors"
	"github.com/gomods/athens/pkg/log"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func TestExistsIncompleteModule(t *testing.T) {
	const module, version = "example.com/mod", "v1.2.3"
	for _, tt := range []struct {
		name    string
		files   []string
		exists  bool
		missing []string
	}{
		{name: "cache miss"},
		{name: "complete", files: []string{"go.mod", "source.zip", "v1.2.3.info"}, exists: true},
		{name: "extra file", files: []string{"go.mod", "v1.2.3.info", "source.zip", "other"}},
		{name: "only mod", files: []string{"go.mod"}, missing: []string{"source.zip", "v1.2.3.info"}},
		{name: "missing mod", files: []string{"source.zip", "v1.2.3.info"}, missing: []string{"go.mod"}},
		{name: "unrelated file", files: []string{"go.mod", "v1.2.3.info", "other"}, missing: []string{"source.zip"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fs := afero.NewMemMapFs()
			store := getStorage(t, fs)
			dir := store.versionLocation(module, version)
			if len(tt.files) > 0 {
				require.NoError(t, fs.MkdirAll(dir, 0o755))
				for _, name := range tt.files {
					require.NoError(t, afero.WriteFile(fs, filepath.Join(dir, name), nil, 0o600))
				}
			}

			var output bytes.Buffer
			ctx := log.SetEntryInContext(t.Context(), log.NewWithOutput(&output, "", slog.LevelWarn, "json"))
			exists, err := store.Exists(ctx, module, version)
			require.NoError(t, err)
			require.Equal(t, tt.exists, exists)
			if len(tt.missing) == 0 {
				require.Empty(t, output.String())
				return
			}
			require.Contains(t, output.String(), `"level":"WARN"`)
			require.Contains(t, output.String(), module+"@"+version)
			require.Contains(t, output.String(), "overwrite")
			for _, name := range tt.missing {
				require.Contains(t, output.String(), name)
			}
		})
	}
}

func TestMissingModuleFileWarning(t *testing.T) {
	const module, version = "example.com/mod", "v1.2.3"
	fs := afero.NewMemMapFs()
	store := getStorage(t, fs)
	var output bytes.Buffer
	ctx := log.SetEntryInContext(t.Context(), log.NewWithOutput(&output, "", slog.LevelWarn, "json"))

	_, err := store.GoMod(ctx, module, version)
	require.True(t, errors.IsNotFoundErr(err))
	require.Empty(t, output.String())

	dir := store.versionLocation(module, version)
	require.NoError(t, fs.MkdirAll(dir, 0o755))
	require.NoError(t, afero.WriteFile(fs, filepath.Join(dir, "go.mod"), nil, 0o600))
	_, err = store.GoMod(ctx, module, version)
	require.NoError(t, err)
	require.Empty(t, output.String())

	_, err = store.Info(ctx, module, version)
	require.True(t, errors.IsNotFoundErr(err))
	require.Contains(t, output.String(), "v1.2.3.info")
	output.Reset()
	_, err = store.Zip(ctx, module, version)
	require.True(t, errors.IsNotFoundErr(err))
	require.Contains(t, output.String(), "source.zip")
	output.Reset()
	require.NoError(t, afero.WriteFile(fs, filepath.Join(dir, "source.zip"), nil, 0o600))
	require.NoError(t, fs.Remove(filepath.Join(dir, "go.mod")))
	_, err = store.GoMod(ctx, module, version)
	require.True(t, errors.IsNotFoundErr(err))
	require.Contains(t, output.String(), "go.mod")
}
