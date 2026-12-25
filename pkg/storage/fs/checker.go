package fs

import (
	"context"
	"os"
	"slices"
	"strings"

	"github.com/gomods/athens/pkg/errors"
	"github.com/gomods/athens/pkg/log"
	"github.com/gomods/athens/pkg/observ"
	"github.com/spf13/afero"
)

func (s *storageImpl) Exists(ctx context.Context, module, version string) (bool, error) {
	const op errors.Op = "fs.Exists"
	_, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	versionedPath := s.versionLocation(module, version)

	files, err := afero.ReadDir(s.filesystem, versionedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, errors.E(op, errors.M(module), errors.V(version), err)
	}

	required := [...]string{"go.mod", "source.zip", version + ".info"}
	var missing []string
	for _, name := range required {
		if !slices.ContainsFunc(files, func(f os.FileInfo) bool {
			return f.Name() == name && !f.IsDir()
		}) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		log.EntryFromContext(ctx).Warnf(
			"Incomplete module cache for %s@%s: missing %s. A new download from VCS may overwrite cached files.",
			module, version, strings.Join(missing, ", "),
		)
		return false, nil
	}

	return len(files) == len(required), nil
}
