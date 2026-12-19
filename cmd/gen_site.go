package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"pgext/cli"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func catalogRoot() (string, error) {
	dir := genDir
	if dir == "" {
		dir = os.Getenv("PGEXT_SITE_DIR")
	}
	if dir == "" {
		dir = "~/pgsty/pgext.cloud"
	}
	return cli.ExpandDir(dir)
}

// A full refresh builds its four existing generators into a private directory
// before installing the completed set into the Hugo checkout.
type catalogStageKey struct{}

func catalogContentDir(cmd *cobra.Command) (string, error) {
	if stage, ok := cmd.Context().Value(catalogStageKey{}).(string); ok {
		return filepath.Join(stage, "content"), nil
	}
	if output, _ := cmd.Flags().GetString("output"); output != "" {
		return cli.ExpandDir(output)
	}
	root, err := catalogRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "content"), nil
}

var genSiteCmd = &cobra.Command{
	Use:   "site",
	Short: "Refresh the standalone Hugo catalog",
	Long:  "Generate extension, list and OS pages, the availability matrix and catalog CSV snapshots in the Hugo checkout.",
	Example: `  pgext gen site
  pgext gen site -D ../pgext-preview
  PGEXT_SITE_DIR=/tmp/preview pgext gen site -d pgext`,
	Args: cobra.NoArgs,
	RunE: generateCatalogSite,
}

func generateCatalogSite(cmd *cobra.Command, _ []string) error {
	root, err := catalogRoot()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(root, ".pgext-gen-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	stage := filepath.Join(work, "site")

	if err := cli.InitDB(dbURL); err != nil {
		return err
	}
	defer cli.CloseDB()

	ctx := cmd.Context()
	logrus.Info("Loading extension data...")
	cache, err := cli.LoadExtensionCache(ctx)
	if err != nil {
		return fmt.Errorf("failed to load extension cache: %w", err)
	}

	stageCtx := withSharedCache(context.WithValue(ctx, catalogStageKey{}, stage), cache)
	cmd.SetContext(stageCtx)
	defer cmd.SetContext(ctx)
	var failures []error
	for _, target := range []*cobra.Command{genPageCmd, genListCmd, genOSCmd, genMatrixCmd} {
		logrus.Infof("Running %s...", target.CommandPath())
		if err := runSubcommand(cmd, target, nil); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", target.CommandPath(), err))
		}
	}
	if err := errors.Join(failures...); err != nil {
		return err
	}
	if err := cli.ExportSiteData(ctx, stage); err != nil {
		return err
	}
	source, _ := cmd.Flags().GetString("site-source")
	if err := stageSiteInputs(stage, root, source); err != nil {
		return err
	}
	if err := publishCatalogSite(stage, root); err != nil {
		return err
	}
	logrus.Infof("Refreshed Hugo catalog in %s", root)
	return nil
}

// Promote only generated paths. An invalid target or a failed generator leaves
// existing pages intact. Roll back already installed files on a rename error.
func publishCatalogSite(stage, root string) error {
	dir, err := os.Open(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(dir.Fd()), syscall.LOCK_UN)

	backup, err := os.MkdirTemp(filepath.Dir(stage), ".previous-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(backup)
	save := func(rel string) error {
		prev := filepath.Join(backup, rel)
		if err := os.MkdirAll(filepath.Dir(prev), 0755); err != nil {
			return err
		}
		return os.Link(filepath.Join(root, rel), prev)
	}
	var changed []string
	err = filepath.WalkDir(stage, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(stage, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(root, rel)
		old, err := os.ReadFile(dst)
		if err == nil {
			fresh, err := os.ReadFile(path)
			if err != nil || bytes.Equal(old, fresh) {
				return err
			}
			if err := save(rel); err != nil {
				return err
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		changed = append(changed, rel)
		return nil
	})
	if err != nil {
		return err
	}
	removed := make(map[string]bool)
	for _, subdir := range []string{"content/e", "content/os"} {
		// Only a full run supplies these directories. Subcommands and site
		// editorial pages never enter the deletion set.
		if _, err := os.Stat(filepath.Join(stage, subdir)); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		entries, err := os.ReadDir(filepath.Join(root, subdir))
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".md" {
				continue
			}
			rel := filepath.Join(subdir, entry.Name())
			if _, err := os.Stat(filepath.Join(stage, rel)); err == nil {
				continue
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			data, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				return err
			}
			if !generatedSitePage(data) {
				continue
			}
			if err := save(rel); err != nil {
				return err
			}
			changed = append(changed, rel)
			removed[rel] = true
		}
	}
	for i, rel := range changed {
		dst := filepath.Join(root, rel)
		var err error
		if removed[rel] {
			err = os.Remove(dst)
		} else {
			err = os.Rename(filepath.Join(stage, rel), dst)
		}
		if err != nil {
			failures := []error{err}
			for _, previous := range changed[:i] {
				dst := filepath.Join(root, previous)
				err := os.Rename(filepath.Join(backup, previous), dst)
				if errors.Is(err, fs.ErrNotExist) {
					err = os.Remove(dst)
				}
				failures = append(failures, err)
			}
			return errors.Join(failures...)
		}
	}
	return nil
}

func generatedSitePage(data []byte) bool {
	header, _, ok := bytes.Cut(data, []byte("\n---\n"))
	if !ok || !bytes.HasPrefix(header, []byte("---\n")) {
		return false
	}
	for _, field := range bytes.Split(header, []byte{'\n'}) {
		if bytes.Equal(field, []byte("pgext_generated: true")) {
			return true
		}
	}
	return false
}

// Fill missing build inputs from the maintained site. A hugo.yaml alone does
// not make a partial checkout buildable. Existing editorial files take precedence.
func stageSiteInputs(stage, root, source string) error {
	if source == "" {
		cliRoot, err := cli.SourceDir()
		if err != nil {
			return err
		}
		source = filepath.Join(filepath.Dir(cliRoot), "pgext.cloud")
		if _, err := os.Stat(filepath.Join(source, "hugo.yaml")); errors.Is(err, fs.ErrNotExist) {
			// A standalone site checkout can supply its own inputs.
			source = root
		}
	}
	source, err := cli.ExpandDir(source)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(source, "hugo.yaml")); err != nil {
		return fmt.Errorf("locate site inputs (use --site-source to select the pgext.cloud checkout): %w", err)
	}
	for _, input := range []string{"hugo.yaml", "go.mod", "go.sum", "Makefile", "LICENSE", "README.md", "assets", "content", "data", "layouts", "static"} {
		err := fs.WalkDir(os.DirFS(source), input, func(rel string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			switch rel {
			case "assets/db", "static/matrix", "static/galaxy/data":
				return fs.SkipDir
			}
			if strings.HasPrefix(entry.Name(), ".") {
				if entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			dst := filepath.Join(stage, rel)
			if _, err := os.Stat(dst); err == nil {
				return nil
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			if info, err := os.Stat(filepath.Join(root, rel)); err == nil {
				if !info.Mode().IsRegular() {
					return fmt.Errorf("expected a site input file at %s", filepath.Join(root, rel))
				}
				return nil
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return err
			}
			data, err := os.ReadFile(filepath.Join(source, rel))
			if err != nil {
				return err
			}
			if filepath.Ext(rel) == ".md" && generatedSitePage(data) {
				return nil
			}
			return os.WriteFile(dst, data, 0644)
		})
		if err != nil {
			return fmt.Errorf("stage site input %s: %w", input, err)
		}
	}
	return nil
}

func init() {
	genSiteCmd.Flags().String("site-source", "", "Hugo checkout supplying layouts and editorial content for a new destination")
}
