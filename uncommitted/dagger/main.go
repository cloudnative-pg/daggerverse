// This module checks for uncommitted git changes

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"dagger/uncommitted/internal/dagger"
)

type Uncommitted struct{}

// CheckUncommitted fails if the git repository in source has new, modified
// or removed files that are not ignored
//
// Example usage: dagger call check-uncommitted --source /path/to/your/repo
func (m *Uncommitted) CheckUncommitted(ctx context.Context, source *dagger.Directory) error {
	changes := source.AsGit().Uncommitted()

	empty, err := changes.IsEmpty(ctx)
	if err != nil {
		return err
	}
	if empty {
		return nil
	}

	added, err := changes.AddedPaths(ctx)
	if err != nil {
		return err
	}
	modified, err := changes.ModifiedPaths(ctx)
	if err != nil {
		return err
	}
	removed, err := changes.RemovedPaths(ctx)
	if err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString("uncommitted changes found:")
	for _, p := range added {
		fmt.Fprintf(&b, "\n  added: %s", p)
	}
	for _, p := range modified {
		fmt.Fprintf(&b, "\n  modified: %s", p)
	}
	for _, p := range removed {
		fmt.Fprintf(&b, "\n  removed: %s", p)
	}
	return errors.New(b.String())
}
