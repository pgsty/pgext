/*
Copyright 2018-2025 Ruohang Feng <rh@vonng.com>
*/
package cmd

import (
	"fmt"
	"os"
	"pgext/cli"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

// Set by release builds; retained in build provenance.
var Version = "dev"
var Commit = "unknown"

// Global flags
var (
	// Database connection
	dbURL string

	// Logging
	logLevel string
	logPath  string
	debug    bool
	logFile  *os.File

	// Command-specific flags
	force   bool
	region  string
	workers int
	retry   int
	scanDir string

	// Query filter flags
	pgVer    int
	osFilter string
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "pgext",
	Short: "PostgreSQL Extension Builder and Catalog",
	Long:  `pgext - build PostgreSQL extensions and manage their catalog`,
	Example: `
  pgext init                    # setup everything (schema + reload)
  pgext schema [-f]             # initialize pgext schema
  pgext reload                  # reload data: fetch + complete parse
  pgext rescan                  # reload data: scan + complete parse
  pgext fetch                   # get repo metadata from upstream
  pgext scan                    # scan local Pigsty repo metadata
  pgext parse                   # atomically populate apt, dnf, bin, pkg
  pgext recap                   # rebuild pkg from current catalog data
  pgext status                  # show metadata status
  pgext repo list               # list package sources from the confgen catalog
  pgext repo add pgsql --plan    # preview repository setup without a database
  pgext gen cc                  # generate pigsty.cc extension content
  pgext gen io                  # generate pigsty.io extension content
  pgext gen page                # generate PGEXT catalog pages
  pgext gen all                 # run every generator
  pgext purge                   # drop pgext schema
  pgext matrix <name>           # show package availability matrix
  pgext bin <name> -p 17 -o el9 # show binary packages with URLs
  pgext info <name>             # show extension information
  pgext env                     # inspect build environment (no database)
  pgext get pgvector            # fetch sources
  pgext dep pgvector -p 18      # install build dependencies
  pgext make pgvector -p 18     # build from prepared inputs
  pgext pkg pgvector -p 18      # get + dep + make
`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return setupLogging()
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if logFile != nil {
			_ = logFile.Close()
			logFile = nil
		}
	},
}

// Execute runs the root command
func Execute() error {
	rootCmd.Version = Version + " (" + Commit + ")"
	return rootCmd.Execute()
}

// setupLogging configures the logging system
func setupLogging() error {
	if debug {
		logLevel = "debug"
	}

	lvl, err := logrus.ParseLevel(logLevel)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	logrus.SetLevel(lvl)

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	if logPath != "" {
		file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
		logFile = file
		logrus.SetOutput(file)
	}

	return nil
}

// initDatabase initializes the database connection
func initDatabase(cmd *cobra.Command, args []string) error {
	if err := cli.InitDB(dbURL); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	dbURL = cli.PGURL
	logrus.Debugf("Connected to database: %s", cli.SanitizeURL(cli.PGURL))
	return nil
}

// closeDatabase closes the database connection.
func closeDatabase(cmd *cobra.Command, args []string) {
	cli.CloseDB()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&dbURL, "database", "d", "", "database connection URL or name (default: $PGURL or "+cli.DefaultPGURL+")")
	rootCmd.PersistentFlags().StringVarP(&logLevel, "log-level", "l", "info", "log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringVar(&logPath, "log-file", "", "log file path (default: stderr)")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "enable debug mode (shorthand for --log-level=debug)")

	// Add all subcommands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(schemaCmd)
	rootCmd.AddCommand(reloadCmd)
	rootCmd.AddCommand(rescanCmd)

	rootCmd.AddCommand(fetchCmd)
	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(parseCmd)
	rootCmd.AddCommand(recapCmd)

	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(matrixCmd)
	for _, action := range []string{"get", "dep", "make", "pkg"} {
		rootCmd.AddCommand(newBuildCommand(action))
	}
	rootCmd.AddCommand(newEnvCommand())
	rootCmd.AddCommand(binCmd)
	rootCmd.AddCommand(extCmd)

	rootCmd.AddCommand(loadCmd)
	rootCmd.AddCommand(repoCmd)
	rootCmd.AddCommand(newDocCommand())
	rootCmd.AddCommand(newSyncCommand())
	rootCmd.AddCommand(purgeCmd)
}
