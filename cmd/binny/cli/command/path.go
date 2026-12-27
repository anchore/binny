package command

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/scylladb/go-set/strset"
	"github.com/spf13/cobra"

	"github.com/anchore/binny"
	"github.com/anchore/binny/cmd/binny/cli/option"
	"github.com/anchore/clio"
)

type PathConfig struct {
	Config      string `json:"config" yaml:"config" mapstructure:"config"`
	option.Core `json:"" yaml:",inline" mapstructure:",squash"`
}

func Path(app clio.Application) *cobra.Command {
	cfg := &PathConfig{
		Core: option.DefaultCore(),
	}

	return app.SetupCommand(&cobra.Command{
		Use:   "path NAME",
		Short: "print the absolute path to an installed tool",
		Args:  cobra.ExactArgs(1),
		PreRunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			if !strset.New(cfg.Tools.Names()...).Has(name) {
				return fmt.Errorf("no tool configured with name: %s", name)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPath(*cfg, args[0], cmd.OutOrStdout())
		},
	}, cfg)
}

func runPath(cfg PathConfig, name string, out io.Writer) error {
	store, err := binny.NewStore(cfg.Root)
	if err != nil {
		return err
	}

	entries := store.GetByName(name)
	switch len(entries) {
	case 0:
		return fmt.Errorf("no tool installed with name: %s", name)
	case 1:
		// pass
	default:
		return fmt.Errorf("multiple tools installed with name: %s", name)
	}

	fullPath, err := filepath.Abs(entries[0].Path())
	if err != nil {
		return fmt.Errorf("unable to resolve path to tool: %w", err)
	}
	if _, err := os.Stat(fullPath); err != nil {
		return fmt.Errorf("tool path is not available: %w", err)
	}

	_, err = fmt.Fprintln(out, fullPath)
	return err
}
