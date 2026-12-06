package cmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spf13/cobra"
)

type defaultCommandContextKey struct{}

func TestGeneratorCommandMounts(t *testing.T) {
	for _, tt := range []struct {
		name   string
		cmd    *cobra.Command
		parent *cobra.Command
	}{
		{name: "gen cc", cmd: ccCmd, parent: genCmd},
		{name: "gen io", cmd: ioCmd, parent: genCmd},
		{name: "gen all", cmd: allCmd, parent: genCmd},
		{name: "gen site", cmd: genSiteCmd, parent: genCmd},
	} {
		if got := tt.cmd.Parent(); got != tt.parent {
			t.Errorf("%s parent = %v, want %s", tt.name, got, tt.parent.CommandPath())
		}
	}

	if genCmd.RunE == nil {
		t.Error("gen should delegate to all when invoked without a subcommand")
	}
	for _, legacyArg := range []string{"typo"} {
		if err := genCmd.Args(genCmd, []string{legacyArg}); err == nil {
			t.Errorf("gen accepted unexpected argument %q", legacyArg)
		}
	}
	if err := allCmd.Args(allCmd, []string{"typo"}); err == nil {
		t.Error("gen all accepted an unexpected positional argument")
	}
	for _, cmd := range rootCmd.Commands() {
		if cmd == ccCmd || cmd == ioCmd || cmd == allCmd {
			t.Errorf("%s remains mounted directly under root", cmd.Name())
		}
	}
}

func TestCatalogOutputFlagsAreScopedToCatalogGenerators(t *testing.T) {
	for _, cmd := range []*cobra.Command{genCmd, allCmd} {
		if flag := cmd.Flags().Lookup("output"); flag != nil {
			t.Errorf("%s unexpectedly exposes --output", cmd.CommandPath())
		}
		if flag := cmd.PersistentFlags().Lookup("output"); flag != nil {
			t.Errorf("%s unexpectedly defines persistent --output", cmd.CommandPath())
		}
	}

	for _, cmd := range []*cobra.Command{genPageCmd, genListCmd, genOSCmd, genMatrixCmd} {
		flag := cmd.Flags().Lookup("output")
		if flag == nil {
			t.Errorf("%s does not expose --output", cmd.CommandPath())
			continue
		}
		if flag.Shorthand != "o" {
			t.Errorf("%s --output shorthand = %q, want o", cmd.CommandPath(), flag.Shorthand)
		}
		if flag.DefValue != "" {
			t.Errorf("%s --output default = %q, want derived from --dir", cmd.CommandPath(), flag.DefValue)
		}
	}
	staticOutput := genMatrixCmd.Flags().Lookup("static-output")
	if staticOutput == nil {
		t.Fatal("gen matrix does not expose --static-output")
	}
	if staticOutput.DefValue != "" {
		t.Fatalf("gen matrix --static-output default = %q, want empty derived default", staticOutput.DefValue)
	}
}

func TestResolveMatrixStaticOutputDir(t *testing.T) {
	for _, tt := range []struct {
		name     string
		content  string
		explicit string
		want     string
	}{
		{name: "repository defaults", content: "content", want: "static"},
		{name: "custom content root", content: "/tmp/site/content", want: "/tmp/site/static"},
		{name: "explicit override", content: "/tmp/site/content", explicit: "/tmp/assets", want: "/tmp/assets"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveMatrixStaticOutputDir(tt.content, tt.explicit); got != tt.want {
				t.Fatalf("resolveMatrixStaticOutputDir(%q, %q) = %q, want %q", tt.content, tt.explicit, got, tt.want)
			}
		})
	}
}

func TestGenListArgsAreCaseInsensitive(t *testing.T) {
	if err := genListCmd.Args(genListCmd, []string{"EXT", "License"}); err != nil {
		t.Fatalf("uppercase list types rejected: %v", err)
	}
	if err := genListCmd.Args(genListCmd, []string{"unknown"}); err == nil {
		t.Fatal("unknown list type accepted")
	}
}

func TestRunSubcommandLifecycle(t *testing.T) {
	caller := &cobra.Command{Use: "caller"}
	target := &cobra.Command{Use: "target"}
	caller.SetContext(context.WithValue(context.Background(), defaultCommandContextKey{}, "caller"))
	target.SetContext(context.WithValue(context.Background(), defaultCommandContextKey{}, "target"))

	var order []string
	checkContext := func(cmd *cobra.Command) {
		if got := cmd.Context().Value(defaultCommandContextKey{}); got != "caller" {
			t.Fatalf("context value = %v, want caller", got)
		}
	}
	target.Args = func(cmd *cobra.Command, args []string) error {
		checkContext(cmd)
		order = append(order, "args")
		return nil
	}
	target.PreRunE = func(cmd *cobra.Command, args []string) error {
		checkContext(cmd)
		order = append(order, "pre")
		return nil
	}
	target.RunE = func(cmd *cobra.Command, args []string) error {
		checkContext(cmd)
		order = append(order, "run")
		return nil
	}
	target.PostRunE = func(cmd *cobra.Command, args []string) error {
		checkContext(cmd)
		order = append(order, "post")
		return nil
	}

	if err := runSubcommand(caller, target, nil); err != nil {
		t.Fatalf("runSubcommand failed: %v", err)
	}
	if got, want := strings.Join(order, ","), "args,pre,run,post"; got != want {
		t.Fatalf("hook order = %q, want %q", got, want)
	}
	if got := target.Context().Value(defaultCommandContextKey{}); got != "target" {
		t.Fatalf("target context after run = %v, want target", got)
	}
}

func TestAllCommandRunsEveryGenerator(t *testing.T) {
	originalRunner := runAllGeneratorCommand
	t.Cleanup(func() { runAllGeneratorCommand = originalRunner })

	sentinel := errors.New("page failed")
	var got []*cobra.Command
	runAllGeneratorCommand = func(caller, target *cobra.Command, args []string) error {
		got = append(got, target)
		if target == genSiteCmd {
			return sentinel
		}
		return nil
	}

	err := allCmd.RunE(allCmd, nil)
	if !errors.Is(err, sentinel) {
		t.Fatalf("all error = %v, want wrapped page error", err)
	}

	want := []*cobra.Command{
		ccCmd,
		ioCmd,
		genSiteCmd,
		genConfCmd,
	}
	if len(got) != len(want) {
		t.Fatalf("all ran %d commands, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("all command %d = %s, want %s", i, got[i].CommandPath(), want[i].CommandPath())
		}
	}
}

func TestGeneratorExamplesUseMountedPaths(t *testing.T) {
	var visit func(*cobra.Command)
	visit = func(cmd *cobra.Command) {
		if strings.Contains(cmd.Example, "pgext cc") {
			t.Errorf("%s example contains legacy pgext cc path", cmd.CommandPath())
		}
		if strings.Contains(cmd.Example, "pgext io") {
			t.Errorf("%s example contains legacy pgext io path", cmd.CommandPath())
		}
		if strings.Contains(cmd.Example, "pgext all") {
			t.Errorf("%s example contains invalid root-level pgext all path", cmd.CommandPath())
		}
		for _, child := range cmd.Commands() {
			visit(child)
		}
	}
	visit(rootCmd)
}

func TestGeneratorCommandsRunAllSubcommandByDefault(t *testing.T) {
	tests := []struct {
		name   string
		parent *cobra.Command
		target *cobra.Command
	}{
		{
			name:   "gen",
			parent: genCmd,
			target: allCmd,
		},
		{
			name:   "cc",
			parent: ccCmd,
			target: ccAllCmd,
		},
		{
			name:   "io",
			parent: ioCmd,
			target: ioAllCmd,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			originalRunE := tt.target.RunE
			originalParentContext := tt.parent.Context()
			originalTargetContext := tt.target.Context()
			tt.parent.SetContext(context.WithValue(context.Background(), defaultCommandContextKey{}, tt.name))
			tt.target.RunE = func(cmd *cobra.Command, args []string) error {
				called = true
				if got := cmd.Context().Value(defaultCommandContextKey{}); got != tt.name {
					t.Fatalf("context value = %v, want %q", got, tt.name)
				}
				if len(args) != 0 {
					t.Fatalf("expected no args, got %v", args)
				}
				return nil
			}
			defer func() {
				tt.target.RunE = originalRunE
				tt.parent.SetContext(originalParentContext)
				tt.target.SetContext(originalTargetContext)
			}()

			if tt.parent.RunE == nil {
				t.Fatalf("%s command has no default RunE", tt.name)
			}
			if err := tt.parent.RunE(tt.parent, nil); err != nil {
				t.Fatalf("%s default RunE failed: %v", tt.name, err)
			}
			if !called {
				t.Fatalf("%s did not delegate to all subcommand", tt.name)
			}
		})
	}
}

func TestCatalogRootAndContentOverrides(t *testing.T) {
	prev := genDir
	t.Cleanup(func() { genDir = prev })
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	flag := genCmd.PersistentFlags().Lookup("dir")
	if flag == nil || flag.Shorthand != "D" {
		t.Fatal("gen must expose -D, --dir")
	}
	for _, tc := range []struct{ name, env, dir, output, want string }{
		{"default", "", "", "", filepath.Join(home, "pgsty", "pgext.cloud", "content")},
		{"environment", "~/preview", "", "", filepath.Join(home, "preview", "content")},
		{"flag", "/from-env", "/from-flag", "", "/from-flag/content"},
		{"content override", "/from-env", "/from-flag", "/custom/pages", "/custom/pages"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PGEXT_SITE_DIR", tc.env)
			genDir = tc.dir
			cmd := &cobra.Command{Use: "page"}
			cmd.SetContext(context.Background())
			cmd.Flags().String("output", tc.output, "")
			got, err := catalogContentDir(cmd)
			if err != nil || got != tc.want {
				t.Fatalf("content directory = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestPublishSiteKeepsExistingPagesOnInvalidDestination(t *testing.T) {
	root := t.TempDir()
	stage := filepath.Join(t.TempDir(), "site")
	for _, dir := range []string{stage, filepath.Join(root, "conflict.md")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []struct{ dir, name, body string }{
		{root, "a.md", "previous"}, {root, "editorial.md", "hand edited"},
		{stage, "a.md", "updated"}, {stage, "conflict.md", "new page"},
	} {
		if err := os.WriteFile(filepath.Join(file.dir, file.name), []byte(file.body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := publishCatalogSite(stage, root); err == nil {
		t.Fatal("expected destination directory conflict")
	}
	got, err := os.ReadFile(filepath.Join(root, "a.md"))
	if err != nil || string(got) != "previous" {
		t.Fatalf("previous page = %q, %v", got, err)
	}
	if err := os.Remove(filepath.Join(root, "conflict.md")); err != nil {
		t.Fatal(err)
	}
	if err := publishCatalogSite(stage, root); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"a.md": "updated", "conflict.md": "new page", "editorial.md": "hand edited"} {
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v", name, got, err)
		}
	}
}

func TestFullSitePrunesOnlyMarkedDetails(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	for _, dir := range []string{root, stage} {
		if err := os.MkdirAll(filepath.Join(dir, "content", "e"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	put := func(dir, name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "content", "e", name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	marked := "---\npgext_generated: true\n---\n"
	put(stage, "current.md", marked)
	put(root, "retired.zh.md", marked)
	put(root, "editorial.md", "---\ntitle: Notes\n---\npgext_generated: true\n")
	if err := publishCatalogSite(stage, root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "content/e/retired.zh.md")); !os.IsNotExist(err) {
		t.Fatalf("obsolete generated translation remains: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "content/e/editorial.md")); err != nil {
		t.Fatal(err)
	}
}

func TestStageSiteInputsCompletesPartialDestination(t *testing.T) {
	source, root, stage := t.TempDir(), t.TempDir(), t.TempDir()
	files := fstest.MapFS{}
	for _, name := range []string{"hugo.yaml", "go.mod", "go.sum", "Makefile", "LICENSE", "README.md", "content/about.md", "assets/css/site.css", "data/home/en.yaml", "layouts/index.html", "static/CNAME"} {
		files[name] = &fstest.MapFile{Data: []byte("from source")}
	}
	if err := os.CopyFS(source, files); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hugo.yaml"), []byte("local settings"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := stageSiteInputs(stage, root, source); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(stage, "hugo.yaml")); !os.IsNotExist(err) {
		t.Fatalf("existing config staged for replacement: %v", err)
	}
	if body, err := os.ReadFile(filepath.Join(stage, "layouts/index.html")); err != nil || string(body) != "from source" {
		t.Fatalf("missing home layout: %q, %v", body, err)
	}
}
