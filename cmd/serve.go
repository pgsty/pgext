/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"pgext/cli"
	"pgext/server"

	"github.com/spf13/cobra"
)

var (
	serveDB          string
	serveListen      string
	serveCacheTTL    time.Duration
	serveReloadToken string
	serveVisitsFile  string
	serveSiteURL     string
)

// defaultVisitsFile points at the retired file-backed counter location; when
// the file exists its counts are imported into pgext.counter once and the
// file is renamed. Counters now persist in the database.
func defaultVisitsFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".pgext", "visits.json")
}

// siteURLDefault reads $PGEXT_SITE_URL, falling back to the production origin.
func siteURLDefault() string {
	if v := os.Getenv("PGEXT_SITE_URL"); v != "" {
		return v
	}
	return "https://pgext.cloud"
}

// serveCmd runs the pgext.cloud web server
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "run the pgext.cloud web server",
	Long: `Serve the PGEXT.CLOUD web application and its query API from this binary.

The server connects to a PostgreSQL database that already has the pgext
schema and catalog loaded (pgext init), keeps an in-memory snapshot of
the catalog as its cache, and renders English and Chinese catalog pages.
The JSON query API lives under /api/v1. Web assets are embedded in the binary.`,
	Example: `
  pgext serve                                    # local dev: postgres:///data (or $PGURL)
  pgext serve --db postgres://user:pw@host/data  # explicit connection string
  pgext serve --db mydb --listen :8080           # database name shorthand, custom port
  curl localhost:8432/api/v1/ext?q=vector        # query the API
`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if serveDB != "" {
			dbURL = serveDB // --db wins over the global -d/--database flag
		}
		return initDatabase(cmd, args)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := server.Serve(ctx, server.Options{
			Listen:      serveListen,
			CacheTTL:    serveCacheTTL,
			Pool:        cli.DB,
			ReloadToken: serveReloadToken,
			VisitsFile:  serveVisitsFile,
			SiteURL:     serveSiteURL,
		}); err != nil {
			return fmt.Errorf("server failed: %w", err)
		}
		return nil
	},
	PostRun: closeDatabase,
}

func init() {
	serveCmd.Flags().StringVar(&serveDB, "db", "", "database connection URL or name (default: $PGURL or postgres:///data)")
	serveCmd.Flags().StringVar(&serveListen, "listen", ":8432", "listen address")
	serveCmd.Flags().DurationVar(&serveCacheTTL, "cache-ttl", 5*time.Minute, "catalog snapshot refresh interval")
	serveCmd.Flags().StringVar(&serveReloadToken, "reload-token", os.Getenv("PGEXT_RELOAD_TOKEN"), "token enabling POST /api/v1/reload (default: $PGEXT_RELOAD_TOKEN; disabled when empty)")
	serveCmd.Flags().StringVar(&serveVisitsFile, "visits-file", defaultVisitsFile(), "legacy visit counter file imported into pgext.counter once (empty: skip)")
	serveCmd.Flags().StringVar(&serveSiteURL, "site-url", siteURLDefault(), "public origin for canonical, hreflang and sitemap URLs (default: $PGEXT_SITE_URL or https://pgext.cloud)")
	rootCmd.AddCommand(serveCmd)
}
