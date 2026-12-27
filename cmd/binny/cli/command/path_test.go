package command

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/anchore/binny"
	"github.com/anchore/binny/cmd/binny/cli/option"
)

func TestRunPathPrintsInstalledTool(t *testing.T) {
	root := t.TempDir()
	store, err := binny.NewStore(root)
	require.NoError(t, err)
	source := filepath.Join(t.TempDir(), "demo")
	require.NoError(t, os.WriteFile(source, []byte("#!/bin/sh\n"), 0o755))
	require.NoError(t, store.AddTool("demo", "1.0.0", source))

	cfg := PathConfig{Core: option.DefaultCore()}
	cfg.Root = root
	var out bytes.Buffer
	require.NoError(t, runPath(cfg, "demo", &out))
	require.Equal(t, filepath.Join(root, "demo")+"\n", out.String())
	_, err = os.Stat(filepath.Join(root, "demo"))
	require.NoError(t, err)
}

func TestRunPathRequiresInstalledTool(t *testing.T) {
	cfg := PathConfig{Core: option.DefaultCore()}
	cfg.Root = t.TempDir()

	var out bytes.Buffer
	err := runPath(cfg, "missing", &out)
	require.ErrorContains(t, err, "no tool installed with name: missing")
	require.Empty(t, out.String())
}

func TestRunPathRequiresAvailableBinary(t *testing.T) {
	root := t.TempDir()
	store, err := binny.NewStore(root)
	require.NoError(t, err)
	source := filepath.Join(t.TempDir(), "demo")
	require.NoError(t, os.WriteFile(source, []byte("#!/bin/sh\n"), 0o755))
	require.NoError(t, store.AddTool("demo", "1.0.0", source))
	require.NoError(t, os.Remove(filepath.Join(root, "demo")))

	cfg := PathConfig{Core: option.DefaultCore()}
	cfg.Root = root
	var out bytes.Buffer
	err = runPath(cfg, "demo", &out)
	require.ErrorContains(t, err, "tool path is not available")
	require.Empty(t, out.String())
}
