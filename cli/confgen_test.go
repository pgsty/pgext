package cli

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"pgext/cli/repo"
	"pgext/db"
)

func TestCategoryWithoutTemplateUsesOnlyKnownPackages(t *testing.T) {
	g := &PigstyConfigGenerator{osCode: "d13"}
	exts := map[string]*ExtensionData{
		"rpm_only": {ID: 1, Alias: "rpm_only", Category: "FDW", RPMPkg: "rpm_only_$v", Available: map[int]bool{18: true}},
		"example": {ID: 2, Alias: "example", Category: "FDW", Available: map[int]bool{18: true},
			VersionPackages: map[int]string{18: "custom-package"}},
	}
	got := g.generateCategoryPackages(exts, []string{"fdw"})[18]["fdw"]
	if got == nil || got.Visible != "custom-package" {
		t.Fatalf("unexpected category packages: %+v", got)
	}
}

func TestGetPackageNameForCategoryUsesTemplate(t *testing.T) {
	rpmGen := &PigstyConfigGenerator{osCode: "el9"}
	debGen := &PigstyConfigGenerator{osCode: "u24"}
	ext := &ExtensionData{
		Name:   "babelfishpg_common",
		RPMPkg: "babelfish_$v",
		DEBPkg: "babelfishpg-$v-babelfish",
	}

	if rpmGen.packagePattern(ext) != ext.RPMPkg || debGen.packagePattern(ext) != ext.DEBPkg {
		t.Fatal("package patterns must preserve the catalog templates")
	}
	if got := rpmGen.getPackageNameForCategory(ext, 17); got != "babelfish_17" {
		t.Fatalf("RPM package = %q, want %q", got, "babelfish_17")
	}
	if got := debGen.getPackageNameForCategory(ext, 17); got != "babelfishpg-17-babelfish" {
		t.Fatalf("DEB package = %q, want %q", got, "babelfishpg-17-babelfish")
	}
}

func TestExtensionMappingRespectsUnavailablePlatform(t *testing.T) {
	g := &PigstyConfigGenerator{osCode: "el9"}
	got := g.generateExtensionMappings(map[string]*ExtensionData{
		"pg_strom": {
			Alias: "pg_strom", RPMPkg: "pg_strom_$v", RPMPG: []int{18, 17},
			Available: map[int]bool{18: false, 17: false},
		},
	})
	if len(got) != 1 || got[0].Package != "pg_strom_$v" || len(got[0].PGVers) != 0 {
		t.Fatalf("expected the template without any available versions, got %+v", got)
	}
	if comment := g.getFuncMap()["formatPGVersions"].(func([]int) string)(got[0].PGVers); comment != "N/A" {
		t.Errorf("version comment = %q, want N/A", comment)
	}
}

func TestPGAuditPackageNamesUseStandardTemplates(t *testing.T) {
	ext := &ExtensionData{
		Name:   "pgaudit",
		Alias:  "pgaudit",
		RPMPkg: "pgaudit_$v",
		DEBPkg: "postgresql-$v-pgaudit",
		// Existing matrix rows must not override the catalog template.
		VersionPackages: map[int]string{14: "pgaudit16_14", 15: "pgaudit17_15"},
	}
	for _, osCode := range []string{"el8", "el9", "el10", "d12", "u24"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{osCode: osCode}
			for _, tt := range []struct {
				pg       int
				rpm, deb string
			}{
				{14, "pgaudit_14", "postgresql-14-pgaudit"},
				{15, "pgaudit_15", "postgresql-15-pgaudit"},
				{16, "pgaudit_16", "postgresql-16-pgaudit"},
				{17, "pgaudit_17", "postgresql-17-pgaudit"},
				{18, "pgaudit_18", "postgresql-18-pgaudit"},
			} {
				want := tt.deb
				if g.isRPM() {
					want = tt.rpm
				}
				if got := g.getPackageNameForCategory(ext, tt.pg); got != want {
					t.Errorf("PG%d package = %q, want %q", tt.pg, got, want)
				}
			}
		})
	}
}

func TestGenerateExtensionMappingsPreferAvailable(t *testing.T) {
	g := &PigstyConfigGenerator{osCode: "el9"}
	extensions := map[string]*ExtensionData{
		"babelfishpg_common": {
			ID:         1,
			Name:       "babelfishpg_common",
			Alias:      "babelfishpg_common",
			Category:   "SIM",
			CategoryID: 1,
			RPMPkg:     "babelfish_$v",
			RPMPG:      []int{17},
			Available: map[int]bool{
				18: true,
				17: true,
			},
		},
	}

	mappings := g.generateExtensionMappings(extensions)
	if len(mappings) != 1 {
		t.Fatalf("expected 1 mapping, got %d", len(mappings))
	}
	if !reflect.DeepEqual(mappings[0].PGVers, []int{18, 17}) {
		t.Fatalf("mapping versions = %v, want %v", mappings[0].PGVers, []int{18, 17})
	}
}

func TestGenerateExtensionMappingsFallbackToDeclaredPG(t *testing.T) {
	tests := []struct {
		name     string
		gen      *PigstyConfigGenerator
		ext      *ExtensionData
		expected []int
	}{
		{
			name: "rpm",
			gen:  &PigstyConfigGenerator{osCode: "el9"},
			ext: &ExtensionData{
				ID:         1,
				Name:       "babelfishpg_common",
				Alias:      "babelfishpg_common",
				Category:   "SIM",
				CategoryID: 1,
				RPMPkg:     "babelfish_$v",
				RPMPG:      []int{17},
				Available:  map[int]bool{},
			},
			expected: []int{17},
		},
		{
			name: "deb",
			gen:  &PigstyConfigGenerator{osCode: "u24"},
			ext: &ExtensionData{
				ID:         1,
				Name:       "babelfishpg_common",
				Alias:      "babelfishpg_common",
				Category:   "SIM",
				CategoryID: 1,
				DEBPkg:     "babelfishpg-$v-babelfish",
				DEBPG:      []int{17},
				Available:  map[int]bool{},
			},
			expected: []int{17},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mappings := tt.gen.generateExtensionMappings(map[string]*ExtensionData{
				tt.ext.Name: tt.ext,
			})
			if len(mappings) != 1 {
				t.Fatalf("expected 1 mapping, got %d", len(mappings))
			}
			if !reflect.DeepEqual(mappings[0].PGVers, tt.expected) {
				t.Fatalf("mapping versions = %v, want %v", mappings[0].PGVers, tt.expected)
			}
		})
	}
}

func TestGenerateExtensionMappingsTreatsHunspellAsRegularPackage(t *testing.T) {
	tests := []struct {
		name    string
		gen     *PigstyConfigGenerator
		wantPkg string
	}{
		{
			name:    "rpm",
			gen:     &PigstyConfigGenerator{osCode: "el9"},
			wantPkg: "hunspell_$v",
		},
		{
			name:    "deb",
			gen:     &PigstyConfigGenerator{osCode: "u24"},
			wantPkg: "postgresql-$v-hunspell",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extensions := map[string]*ExtensionData{
				"hunspell_cs_cz": {
					ID:         2270,
					Name:       "hunspell_cs_cz",
					Alias:      "hunspell",
					Category:   "FTS",
					CategoryID: 21,
					RPMPkg:     "hunspell_$v",
					DEBPkg:     "postgresql-$v-hunspell",
					Available: map[int]bool{
						18: true,
						17: true,
					},
				},
				"hunspell_de_de": {
					ID:         2271,
					Name:       "hunspell_de_de",
					Alias:      "hunspell",
					Category:   "FTS",
					CategoryID: 21,
					RPMPkg:     "hunspell_$v",
					DEBPkg:     "postgresql-$v-hunspell",
					Available: map[int]bool{
						18: true,
						17: true,
					},
				},
			}

			mappings := tt.gen.generateExtensionMappings(extensions)
			if len(mappings) != 1 {
				t.Fatalf("expected 1 regular hunspell mapping, got %d: %#v", len(mappings), mappings)
			}
			if mappings[0].Name != "hunspell" {
				t.Fatalf("mapping name = %q, want hunspell", mappings[0].Name)
			}
			if mappings[0].Package != tt.wantPkg {
				t.Fatalf("mapping package = %q, want %q", mappings[0].Package, tt.wantPkg)
			}
			if !reflect.DeepEqual(mappings[0].PGVers, []int{18, 17}) {
				t.Fatalf("mapping versions = %v, want %v", mappings[0].PGVers, []int{18, 17})
			}
		})
	}
}

func TestIndividualAliasesIndependentOfCategoryVisibility(t *testing.T) {
	for _, tc := range []struct {
		os, hidden, fallback string
	}{
		{"el9", "private_name_$v", "other_ext_$v"},
		{"d13", "postgresql-$v-private-name", "postgresql-$v-other-ext"},
	} {
		t.Run(tc.os, func(t *testing.T) {
			g := NewPigstyConfigGenerator(nil, tc.os+".x86_64", false)
			exts := map[string]*ExtensionData{
				"hidden_ext": {
					ID: 1, Alias: "hidden_ext", Category: "FDW",
					RPMPkg: "private_name_$v", DEBPkg: "postgresql-$v-private-name",
					Available: map[int]bool{18: true}, VersionHidden: map[int]bool{18: true},
				},
				"other_ext": {
					ID: 2, Alias: "other_ext", Category: "FDW", Available: map[int]bool{18: false},
				},
			}
			got := g.generateExtensionMappings(exts)
			if len(got) != 2 || got[0].Package != tc.hidden || got[1].Package != tc.fallback {
				t.Fatalf("individual aliases = %+v", got)
			}
			if !reflect.DeepEqual(got[0].PGVers, []int{18}) || len(got[1].PGVers) != 0 {
				t.Fatalf("unexpected version annotations: %+v", got)
			}
			group := g.generateCategoryPackages(exts, []string{"fdw"})[18]["fdw"]
			if group == nil || group.Visible != "" || group.Hidden != strings.ReplaceAll(tc.hidden, "$v", "18") {
				t.Fatalf("category must list only the hidden build in its comment: %+v", group)
			}
		})
	}
}

func TestGenerateExtensionMappingsSkipsForkBoundExtensions(t *testing.T) {
	g := &PigstyConfigGenerator{osCode: "el9"}
	extensions := map[string]*ExtensionData{
		"orioledb": {
			ID:         1,
			Name:       "orioledb",
			Alias:      "orioledb",
			Category:   "FEAT",
			CategoryID: 1,
			RPMPkg:     "orioledb_$v",
			RPMPG:      []int{18, 17, 16},
			Available:  map[int]bool{},
			ForkBound:  true,
		},
		"pg_graphql": {
			ID:         2,
			Name:       "pg_graphql",
			Alias:      "pg_graphql",
			Category:   "FEAT",
			CategoryID: 1,
			RPMPkg:     "pg_graphql_$v",
			RPMPG:      []int{18},
			Available:  map[int]bool{},
		},
	}

	mappings := g.generateExtensionMappings(extensions)
	if len(mappings) != 1 {
		t.Fatalf("expected 1 non-fork mapping, got %d: %#v", len(mappings), mappings)
	}
	if mappings[0].Name != "pg_graphql" {
		t.Fatalf("mapping name = %q, want pg_graphql", mappings[0].Name)
	}
}

func TestEL9ARMPatroniUsesNoarchPackageSelectors(t *testing.T) {
	g := &PigstyConfigGenerator{
		osCode:    "el9",
		arch:      "aarch64",
		constants: GetConfigConstants(),
	}
	funcs := g.getFuncMap()

	pgsqlUtility := funcs["getPgsqlUtility"].(func() string)()
	wantPackages := []string{
		"patroni.noarch",
		"patroni-etcd.noarch",
	}
	for _, pkg := range wantPackages {
		if !strings.Contains(pgsqlUtility, pkg) {
			t.Fatalf("pgsql utility package list missing %q: %q", pkg, pgsqlUtility)
		}
	}
	for _, stalePackage := range []string{"patroni-4.1.2", "patroni-etcd-4.1.2", "patroni-4.1.3", "patroni-etcd-4.1.3"} {
		if strings.Contains(pgsqlUtility, stalePackage) {
			t.Fatalf("pgsql utility package list contains stale patroni version: %q", pgsqlUtility)
		}
	}

	getUtilPkg := funcs["getUtilPkg"].(func(string, string) string)
	if got := getUtilPkg("patroni", "patroni patroni-etcd"); got != "patroni.noarch patroni-etcd.noarch" {
		t.Fatalf("patroni util package list = %q", got)
	}
	wantCommon := "patroni.noarch patroni-etcd.noarch pgbouncer pgbackrest pg-exporter pgbackrest-exporter vip-manager"
	if got := getUtilPkg("pgsql-common", "patroni patroni-etcd pgbouncer"); got != wantCommon {
		t.Fatalf("pgsql-common util package list = %q, want %q", got, wantCommon)
	}
}

func TestDebNodePackageAliasesUseBind9DNSUtils(t *testing.T) {
	for _, osCode := range []string{"d12", "d13", "u22", "u24", "u26"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osCode:    osCode,
				constants: GetConfigConstants(),
			}
			funcs := g.getFuncMap()

			packages := fieldPackages(
				funcs["getDebNodePackage1"].(func() string)(),
				funcs["getNodePackage2"].(func() string)(),
				funcs["getNodePackage3"].(func() string)(),
			)
			hasBind9DNSUtils := false
			for _, pkg := range packages {
				if pkg == "bind9-dnsutils" {
					hasBind9DNSUtils = true
				}
				if pkg == "dnsutils" {
					t.Fatalf("node package aliases contain legacy dnsutils package: %q", strings.Join(packages, " "))
				}
			}
			if !hasBind9DNSUtils {
				t.Fatalf("node package aliases missing bind9-dnsutils: %q", strings.Join(packages, " "))
			}
		})
	}
}

func TestRPMNodePackageAliasesUseBindUtils(t *testing.T) {
	for _, osCode := range []string{"el8", "el9", "el10"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osCode:    osCode,
				constants: GetConfigConstants(),
			}
			funcs := g.getFuncMap()

			packages := fieldPackages(
				funcs["getNodePackage1"].(func() string)(),
				funcs["getNodePackage2"].(func() string)(),
				funcs["getNodePackage3"].(func() string)(),
			)
			hasBindUtils := false
			for _, pkg := range packages {
				if pkg == "bind-utils" {
					hasBindUtils = true
				}
				if pkg == "bind9-utils" || pkg == "bind9.18-utils" {
					t.Fatalf("node package aliases contain nonstandard RPM DNS utilities package: %q", strings.Join(packages, " "))
				}
			}
			if !hasBindUtils {
				t.Fatalf("node package aliases missing bind-utils: %q", strings.Join(packages, " "))
			}
		})
	}
}

func TestRPMNodePackage1IncludesACL(t *testing.T) {
	constants := GetConfigConstants()
	if !containsToken(constants.RPMCommonPkg[3], "acl") {
		t.Fatalf("RPMCommonPkg node-package1 missing acl: %q", constants.RPMCommonPkg[3])
	}

	for _, osCode := range []string{"el8", "el9", "el10"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osName:    osCode + ".x86_64",
				osCode:    osCode,
				arch:      "x86_64",
				constants: constants,
			}
			funcs := g.getFuncMap()

			nodePackage1 := funcs["getNodePackage1"].(func() string)()
			if !containsToken(nodePackage1, "acl") {
				t.Fatalf("node-package1 missing acl: %q", nodePackage1)
			}
		})
	}

	rendered := renderRPMTemplateForTest(t, "el9.x86_64", "el9")

	required := []string{
		"bash,python3,sudo,acl,ca-certificates,openssl,curl,wget,lz4,zstd",
		"node-package1:           \"bash python3 sudo acl ca-certificates openssl curl wget lz4 zstd",
		"node-package3:           \"zlib readline xz glibc-langpack-en",
	}
	for _, fragment := range required {
		if !strings.Contains(rendered, fragment) {
			t.Fatalf("rendered RPM config missing expected fragment: %q", fragment)
		}
	}
}

func TestNodePackagesDefaultRenderedAsThreeAlignedGroups(t *testing.T) {
	tests := []struct {
		name     string
		rendered string
		want     []string
	}{
		{
			name:     "rpm",
			rendered: renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
			want: []string{
				"bash,python3,sudo,acl,ca-certificates,openssl,curl,wget,lz4,zstd,unzip,bzip2,gzip,tar,tzdata,chrony,openssh-server,util-linux,rsync,psmisc,logrotate",
				"pv,jq,git,make,patch,lsof,less,ncdu,htop,iotop,socat,net-tools,telnet,ipvsadm,tuned,numactl,nvme-cli,sysstat,keepalived,etcd,haproxy,vector,pig,uv,wg",
				"zlib,readline,xz,glibc-langpack-en,cronie,openssh-clients,node-exporter,bind-utils,iproute,iputils,nmap-ncat,procps-ng,vim-minimal,yum,audit,grubby,chkconfig",
			},
		},
		{
			name:     "deb",
			rendered: renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
			want: []string{
				"bash,python3,sudo,acl,ca-certificates,openssl,curl,wget,lz4,zstd,unzip,bzip2,gzip,tar,tzdata,chrony,openssh-server,util-linux,rsync,psmisc,logrotate",
				"pv,jq,git,make,patch,lsof,less,ncdu,htop,iotop,socat,net-tools,telnet,ipvsadm,tuned,numactl,nvme-cli,sysstat,keepalived,etcd,haproxy,vector,pig,uv,wg",
				"zlib1g,libreadline-dev,xz-utils,locales,cron,openssh-client,node-exporter,bind9-dnsutils,iproute2,iputils-ping,netcat-openbsd,procps,vim-tiny",
			},
		},
	}

	var commonLines []string
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nodePackagesDefaultLines(tt.rendered)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("node_packages_default lines = %#v, want %#v", got, tt.want)
			}
			if !strings.Contains(tt.rendered, "node-package3:") {
				t.Fatalf("rendered config missing node-package3 alias")
			}
			if commonLines == nil {
				commonLines = got[:2]
			} else if !reflect.DeepEqual(got[:2], commonLines) {
				t.Fatalf("first two node package lines not aligned: got %#v, want %#v", got[:2], commonLines)
			}
		})
	}
}

func TestConfigTemplatesDoNotEmitSystemdDir(t *testing.T) {
	tests := map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	}
	for name, rendered := range tests {
		t.Run(name, func(t *testing.T) {
			if strings.Contains(rendered, "systemd_dir:") {
				t.Fatal("generated config still contains the obsolete systemd_dir variable")
			}
		})
	}
}

func TestConfigTemplatesEmitTunedProfileDir(t *testing.T) {
	tests := []struct {
		osCode string
		want   string
	}{
		{osCode: "el8", want: "/etc/tuned"},
		{osCode: "el9", want: "/etc/tuned"},
		{osCode: "el10", want: "/etc/tuned/profiles"},
		{osCode: "d12", want: "/etc/tuned"},
		{osCode: "d13", want: "/etc/tuned/profiles"},
		{osCode: "u22", want: "/etc/tuned"},
		{osCode: "u24", want: "/etc/tuned"},
		{osCode: "u26", want: "/etc/tuned/profiles"},
	}

	for _, tt := range tests {
		t.Run(tt.osCode, func(t *testing.T) {
			osName := tt.osCode + ".x86_64"
			var rendered string
			if strings.HasPrefix(tt.osCode, "el") {
				rendered = renderRPMTemplateForTest(t, osName, tt.osCode)
			} else {
				rendered = renderDEBTemplateForTest(t, osName, tt.osCode)
			}
			want := "node_tuned_profile_dir: " + tt.want
			if !strings.Contains(rendered, want) {
				t.Fatalf("rendered config missing %q", want)
			}
		})
	}
}

func TestRPMTemplateRepositoryExclusions(t *testing.T) {
	const wantMeta = "meta: { excludepkgs: 'postgresql* libpq*' }"

	for _, osCode := range []string{"el8", "el9", "el10"} {
		t.Run(osCode, func(t *testing.T) {
			rendered := renderRPMTemplateForTest(t, osCode+".x86_64", osCode)
			appstream := renderedRepoUpstreamLine(rendered, "appstream")
			if appstream == "" {
				t.Fatal("rendered RPM config missing appstream repo")
			}
			if !strings.Contains(appstream, "releases: [8,9,10]") {
				t.Fatalf("appstream repo no longer covers EL8/9/10: %q", appstream)
			}
			if !strings.Contains(appstream, wantMeta) {
				t.Fatalf("appstream repo missing distro PostgreSQL exclude meta: %q", appstream)
			}

			epel := renderedRepoUpstreamLine(rendered, "epel")
			if !strings.Contains(epel, "releases: [8,9,10]") || !strings.Contains(epel, "arch: [x86_64, aarch64]") {
				t.Fatalf("EPEL should cover both architectures on EL8/9/10: %q", epel)
			}
			if !strings.Contains(epel, "excludepkgs: 'pgbouncer'") {
				t.Fatalf("EPEL should exclude the exact pgbouncer package: %q", epel)
			}

			for _, repo := range []string{"baseos", "extras", "powertools", "crb", "pgdg-common", "pigsty-pgsql"} {
				line := renderedRepoUpstreamLine(rendered, repo)
				if line == "" {
					t.Fatalf("rendered RPM config missing %s repo", repo)
				}
				if strings.Contains(line, "excludepkgs") {
					t.Fatalf("%s repo should not carry PostgreSQL exclude meta: %q", repo, line)
				}
			}
		})
	}
}

func TestNodePackagesDefaultPreservesLegacyPackagesExceptTcpdump(t *testing.T) {
	tests := []struct {
		name     string
		rendered string
		legacy   []string
	}{
		{
			name:     "rpm",
			rendered: renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
			legacy: commaPackages(
				"lz4,unzip,bzip2,pv,jq,git,ncdu,make,patch,bash,lsof,wget,tuned,nvme-cli,numactl,sysstat,iotop,htop,rsync,acl,tcpdump",
				"python3,socat,net-tools,ipvsadm,telnet,ca-certificates,openssl,keepalived,etcd,haproxy,chrony,cronie,pig,uv",
				"zlib,yum,audit,bind-utils,readline,vim-minimal,node-exporter,grubby,openssh-server,openssh-clients,chkconfig,vector",
			),
		},
		{
			name:     "deb",
			rendered: renderDEBTemplateForTest(t, "u22.x86_64", "u22"),
			legacy: commaPackages(
				"lz4,unzip,bzip2,pv,jq,git,ncdu,make,patch,bash,lsof,wget,tuned,nvme-cli,numactl,sysstat,iotop,htop,rsync,tcpdump",
				"python3,socat,net-tools,ipvsadm,telnet,ca-certificates,openssl,keepalived,etcd,haproxy,chrony,cron,pig,uv",
				"zlib1g,acl,bind9-dnsutils,libreadline-dev,vim-tiny,node-exporter,openssh-server,openssh-client,vector",
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := commaPackages(nodePackagesDefaultLines(tt.rendered)...)
			assertNoToken(t, current, "tcpdump")
			assertContainsAllExcept(t, current, tt.legacy, "tcpdump")
		})
	}
}

func TestNodePackageAliasesPreserveLegacyPackagesExceptTcpdump(t *testing.T) {
	constants := GetConfigConstants()
	oldRPMNodePackage1 := "lz4 unzip bzip2 zlib yum pv jq git ncdu make patch bash lsof wget tuned nvme-cli numactl grubby sysstat iotop htop rsync acl tcpdump perf"
	oldRPMNodePackage2 := "netcat socat ftp net-tools ipvsadm bind-utils telnet audit ca-certificates readline vim-minimal keepalived openssl openssh-server openssh-clients chrony cronie"
	for _, osCode := range []string{"el8", "el9", "el10"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osName:    osCode + ".x86_64",
				osCode:    osCode,
				arch:      "x86_64",
				constants: constants,
			}
			funcs := g.getFuncMap()

			legacyNodePackage1 := oldRPMNodePackage1 + " chkconfig uv"
			current := fieldPackages(
				funcs["getNodePackage1"].(func() string)(),
				funcs["getNodePackage2"].(func() string)(),
				funcs["getNodePackage3"].(func() string)(),
			)

			assertNoToken(t, current, "tcpdump")
			assertNoToken(t, current, "flamegraph")
			assertContainsAllExcept(t, current, fieldPackages(legacyNodePackage1, oldRPMNodePackage2), "tcpdump")
		})
	}

	oldDEBNodePackage1 := "lz4 unzip bzip2 zlib1g pv jq git ncdu make patch bash lsof wget tuned nvme-cli numactl sysstat iotop htop rsync tcpdump acl chrony cron uv"
	oldU24NodePackage1 := "lz4 unzip bzip2 zlib1g pv jq git ncdu make patch bash lsof wget tuned nvme-cli numactl sysstat iotop htop rsync acl chrony cron uv"
	oldDEBNodePackage2 := "netcat-openbsd socat net-tools ipvsadm bind9-dnsutils telnet ca-certificates libreadline-dev vim-tiny keepalived openssl openssh-server openssh-client"
	for _, osCode := range []string{"d12", "d13", "u22", "u24", "u26"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osName:    osCode + ".x86_64",
				osCode:    osCode,
				arch:      "x86_64",
				constants: constants,
			}
			funcs := g.getFuncMap()

			legacyNodePackage1 := oldDEBNodePackage1
			if osCode == "u24" {
				legacyNodePackage1 = oldU24NodePackage1
			}
			current := fieldPackages(
				funcs["getDebNodePackage1"].(func() string)(),
				funcs["getNodePackage2"].(func() string)(),
				funcs["getNodePackage3"].(func() string)(),
			)

			assertNoToken(t, current, "tcpdump")
			assertContainsAllExcept(t, current, fieldPackages(legacyNodePackage1, oldDEBNodePackage2), "tcpdump")
		})
	}
}

func TestExtraModulesDownloadAliasExcludesOpenCode(t *testing.T) {
	constants := GetConfigConstants()
	for name, packages := range map[string]string{
		"rpm": constants.RPMCommonPkg[2],
		"deb": constants.DEBCommonPkg[2],
	} {
		t.Run(name, func(t *testing.T) {
			if containsToken(packages, "opencode") {
				t.Fatalf("extra-modules download alias contains opencode: %q", packages)
			}
		})
	}

	for name, rendered := range map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	} {
		t.Run(name+"-rendered", func(t *testing.T) {
			for _, line := range strings.Split(rendered, "\n") {
				if strings.Contains(line, "extra-modules:") && strings.Contains(line, "opencode") {
					t.Fatalf("rendered extra-modules download alias contains opencode: %q", line)
				}
			}
		})
	}
}

func TestRPMBootstrapExcludesModulemdTools(t *testing.T) {
	constants := GetConfigConstants()
	for _, distro := range []string{"rpm", "el8", "el9"} {
		if containsToken(constants.DistroAdhocPkg[distro], "modulemd-tools") {
			t.Fatalf("%s node-bootstrap still contains modulemd-tools", distro)
		}
	}
	for osCode, rendered := range map[string]string{
		"el8.x86_64": renderRPMTemplateForTest(t, "el8.x86_64", "el8"),
		"el9.x86_64": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
	} {
		if containsToken(renderedPackageAliasValue(rendered, "node-bootstrap"), "modulemd-tools") {
			t.Fatalf("rendered %s node-bootstrap still contains modulemd-tools", osCode)
		}
	}
}

func TestBootstrapPackagesUseSow(t *testing.T) {
	constants := GetConfigConstants()
	for distro, packages := range constants.DistroAdhocPkg {
		t.Run(distro, func(t *testing.T) {
			if !containsToken(packages, "sow") {
				t.Fatalf("node-bootstrap missing sow: %q", packages)
			}
			for _, legacy := range []string{"createrepo_c", "dpkg-dev"} {
				if containsToken(packages, legacy) {
					t.Fatalf("node-bootstrap still contains legacy repo generator %q: %q", legacy, packages)
				}
			}
		})
	}

	for osCode, rendered := range map[string]string{
		"el9.x86_64": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"u24.x86_64": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	} {
		t.Run(osCode+"-rendered", func(t *testing.T) {
			bootstrap := renderedPackageAliasValue(rendered, "node-bootstrap")
			if !containsToken(bootstrap, "sow") {
				t.Fatalf("rendered node-bootstrap missing sow: %q", bootstrap)
			}
		})
	}
}

func TestDefaultOfflinePackagesUseSiloAndExcludeFerretDB(t *testing.T) {
	constants := GetConfigConstants()
	for name, aliases := range map[string][]string{
		"rpm": constants.RPMCommonPkg,
		"deb": constants.DEBCommonPkg,
	} {
		t.Run(name, func(t *testing.T) {
			infraPackages := aliases[0]
			for _, pkg := range []string{"redis", "valkey", "silo", "mcli", "lego"} {
				if !containsToken(infraPackages, pkg) {
					t.Fatalf("infra-package missing %q: %q", pkg, infraPackages)
				}
			}
			if containsToken(infraPackages, "minio") {
				t.Fatalf("infra-package still contains minio: %q", infraPackages)
			}

			extraModules := aliases[2]
			for _, pkg := range []string{"ferretdb", "ferretdb2", "lego"} {
				if containsToken(extraModules, pkg) {
					t.Fatalf("extra-modules still contains %q: %q", pkg, extraModules)
				}
			}
		})
	}

	for name, rendered := range map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	} {
		t.Run(name+"-rendered", func(t *testing.T) {
			infraPackages := renderedPackageAliasValue(rendered, "infra-package")
			for _, pkg := range []string{"valkey", "silo"} {
				if !containsToken(infraPackages, pkg) {
					t.Fatalf("rendered infra-package missing %q: %q", pkg, infraPackages)
				}
			}
			if containsToken(infraPackages, "minio") {
				t.Fatalf("rendered infra-package still contains minio: %q", infraPackages)
			}
			if containsToken(renderedPackageAliasValue(rendered, "extra-modules"), "ferretdb2") {
				t.Fatalf("rendered extra-modules still contains ferretdb2")
			}
		})
	}
}

func TestDefaultDownloadGroupsExcludeOptInPackages(t *testing.T) {
	el9ARMGen := NewPigstyConfigGenerator(nil, "el9.aarch64", false)
	el9ARM, err := el9ARMGen.renderConfig(el9ARMGen.buildTemplateData(map[string]*ExtensionData{}, nil, map[int]map[string]*CategoryPkgList{}, nil))
	if err != nil {
		t.Fatal(err)
	}
	targets := map[string]string{
		"el8.x86_64":  renderRPMTemplateForTest(t, "el8.x86_64", "el8"),
		"el9.x86_64":  renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"el9.aarch64": el9ARM,
		"el10.x86_64": renderRPMTemplateForTest(t, "el10.x86_64", "el10"),
		"u24.x86_64":  renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	}

	for osName, rendered := range targets {
		t.Run(osName, func(t *testing.T) {
			infraPackages := renderedPackageAliasValue(rendered, "infra-package")
			for _, excluded := range []string{"openbao", "kes"} {
				if containsToken(infraPackages, excluded) {
					t.Fatalf("infra-package still contains %q: %q", excluded, infraPackages)
				}
			}

			extraModules := renderedPackageAliasValue(rendered, "extra-modules")
			for _, excluded := range []string{"barn", "duckdb", "juicefs", "vray"} {
				if containsToken(extraModules, excluded) {
					t.Fatalf("extra-modules still contains %q: %q", excluded, extraModules)
				}
			}

			nodePackage3 := renderedPackageAliasValue(rendered, "node-package3")
			if containsToken(nodePackage3, "flamegraph") {
				t.Fatalf("node-package3 still contains flamegraph: %q", nodePackage3)
			}

			pgsqlUtility := renderedPackageAliasValue(rendered, "pgsql-utility")
			for _, excluded := range []string{"pgbadger", "pgFormatter", "pgformatter", "timescaledb-event-streamer"} {
				if containsToken(pgsqlUtility, excluded) {
					t.Fatalf("pgsql-utility still contains %q: %q", excluded, pgsqlUtility)
				}
			}

			infraExtra := renderedPackageAliasValue(rendered, "infra-extra")
			for _, want := range []string{"openbao", "kes", "juicefs", "duckdb", "vray"} {
				if !containsToken(infraExtra, want) {
					t.Fatalf("infra-extra missing %q: %q", want, infraExtra)
				}
			}

			if got := renderedPackageAliasValue(rendered, "pgbadger"); got != "pgbadger" {
				t.Fatalf("pgbadger alias = %q, want %q", got, "pgbadger")
			}
			wantFormatter := "pgformatter"
			if strings.HasPrefix(osName, "el") {
				wantFormatter = "pgFormatter"
			}
			if got := renderedPackageAliasValue(rendered, "pgformatter"); got != wantFormatter {
				t.Fatalf("pgformatter alias = %q, want %q", got, wantFormatter)
			}
			wantTSUtils := "timescaledb-tools timescaledb-event-streamer"
			if got := renderedPackageAliasValue(rendered, "timescaledb-utils"); got != wantTSUtils {
				t.Fatalf("timescaledb-utils alias = %q, want %q", got, wantTSUtils)
			}
		})
	}
}

func TestKafkaPackageAliases(t *testing.T) {
	runtimes := map[string]string{
		"el8": "java-17-openjdk-headless", "el9": "java-17-openjdk-headless", "el10": "java-21-openjdk-headless",
		"d12": "openjdk-17-jre-headless", "d13": "openjdk-21-jre-headless",
		"u22": "openjdk-17-jre-headless", "u24": "openjdk-17-jre-headless", "u26": "openjdk-17-jre-headless",
	}
	for _, platform := range db.SupportedOSPlatforms() {
		t.Run(platform, func(t *testing.T) {
			code, _, _ := strings.Cut(platform, ".")
			rendered := renderConfigTemplateForTest(t, platform, code)
			if got := renderedPackageAliasValue(rendered, "java-runtime"); got == "" || got != runtimes[code] {
				t.Errorf("java-runtime = %q, want %q", got, runtimes[code])
			}
			if got := renderedPackageAliasValue(rendered, "kafka-stack"); got != "kafka kafka-exporter jmx-exporter" {
				t.Errorf("unexpected kafka-stack alias %q", got)
			}
			if got := renderedPackageAliasValue(rendered, "kafka"); got != "" {
				t.Fatalf("rendered config still exposes legacy kafka alias: %q", got)
			}
			if got := renderedPackageAliasValue(rendered, "jmx-exporter"); got != "" {
				t.Fatalf("rendered config exposes standalone jmx-exporter alias: %q", got)
			}
		})
	}
}

func TestMySQL84RepoAndPackageContract(t *testing.T) {
	rpm := renderRPMTemplateForTest(t, "el9.x86_64", "el9")
	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")

	rpmMySQL := renderedRepoUpstreamLine(rpm, "mysql")
	for _, fragment := range []string{
		"description: 'MySQL 8.4 LTS'",
		"mysql-8.4-community",
		"mirrors.ustc.edu.cn/mysql-repo",
		"meta: { module_hotfixes: 1 }",
	} {
		if !strings.Contains(rpmMySQL, fragment) {
			t.Fatalf("RPM mysql repo missing %q: %q", fragment, rpmMySQL)
		}
	}
	for _, repo := range []string{"mysql-tools", "pxb84"} {
		line := renderedRepoUpstreamLine(rpm, repo)
		if line == "" {
			t.Fatalf("RPM config missing %s repository", repo)
		}
		if strings.Contains(line, "meta:") {
			t.Fatalf("RPM %s repo should not carry meta: %q", repo, line)
		}
	}
	if rpmPXB := renderedRepoUpstreamLine(rpm, "pxb84"); !strings.Contains(rpmPXB, "mirrors.cloud.tencent.com/percona/pxb-84-lts/yum/release") {
		t.Fatalf("RPM pxb84 repo missing China mirror: %q", rpmPXB)
	}
	debMySQL := renderedRepoUpstreamLine(deb, "mysql")
	for _, fragment := range []string{
		"description: 'MySQL 8.4 LTS'",
		"releases: [   12,13,22,24   ]",
		"mysql-8.4-lts",
		"mirrors.ustc.edu.cn/mysql-repo",
	} {
		if !strings.Contains(debMySQL, fragment) {
			t.Fatalf("DEB mysql repo missing %q: %q", fragment, debMySQL)
		}
	}
	if strings.Contains(debMySQL, "meta:") {
		t.Fatalf("DEB mysql repo should not carry meta: %q", debMySQL)
	}
	if strings.Contains(debMySQL, "mysql-tools") || strings.Contains(debMySQL, "mysql-8.0") {
		t.Fatalf("DEB mysql repo still enables a non-8.4 server/tools component: %q", debMySQL)
	}
	debPXB := renderedRepoUpstreamLine(deb, "pxb84")
	if !strings.Contains(debPXB, "repo.percona.com/pxb-84-lts/apt") {
		t.Fatalf("DEB pxb84 repo missing upstream URL: %q", debPXB)
	}
	if !strings.Contains(debPXB, "mirrors.cloud.tencent.com/percona/pxb-84-lts/apt") {
		t.Fatalf("DEB pxb84 repo missing China mirror: %q", debPXB)
	}
	if strings.Contains(debPXB, "meta:") {
		t.Fatalf("DEB pxb84 repo should not carry meta: %q", debPXB)
	}

	if got := renderedPackageAliasValue(rpm, "mysql"); got != "mysql-community-server mysql-community-client mysql-shell mysql-router-community percona-xtrabackup-84 mysqld-exporter" {
		t.Fatalf("RPM mysql alias = %q", got)
	}
	if got := renderedPackageAliasValue(deb, "mysql"); got != "mysql-server mysql-client mysql-shell mysql-router-community percona-xtrabackup-84 mysqld-exporter" {
		t.Fatalf("DEB mysql alias = %q", got)
	}
}

func TestPerconaTDERepoURLs(t *testing.T) {
	tests := []struct {
		name     string
		rendered string
		want     string
	}{
		{
			name:     "rpm",
			rendered: renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
			want:     "default: 'https://repo.percona.com/ppg-18.4/yum/release/$releasever/RPMS/$basearch'",
		},
		{
			name:     "deb",
			rendered: renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
			want:     "default: 'https://repo.percona.com/ppg-18.4/apt ${distro_codename} main'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line := renderedRepoUpstreamLine(tt.rendered, "percona")
			if !strings.Contains(line, tt.want) {
				t.Fatalf("Percona TDE repository = %q, want %q", line, tt.want)
			}
			if strings.Contains(line, "http://repo.percona.com") {
				t.Fatalf("Percona TDE repository must use HTTPS: %q", line)
			}
		})
	}
}

func TestInfraPackageNamesAndLegacyAliases(t *testing.T) {
	legacyAliases := map[string]string{
		"blackbox_exporter":   "blackbox-exporter",
		"kafka_exporter":      "kafka-exporter",
		"keepalived_exporter": "keepalived-exporter",
		"mongodb_exporter":    "mongodb-exporter",
		"mysqld_exporter":     "mysqld-exporter",
		"nginx_exporter":      "nginx-exporter",
		"node_exporter":       "node-exporter",
		"pg_exporter":         "pg-exporter",
		"pgbackrest_exporter": "pgbackrest-exporter",
		"redis_exporter":      "redis-exporter",
		"zfs_exporter":        "zfs-exporter",
	}

	for name, rendered := range map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	} {
		t.Run(name, func(t *testing.T) {
			for oldName, newName := range legacyAliases {
				if got := renderedPackageAliasValue(rendered, oldName); got != newName {
					t.Errorf("legacy alias %s = %q, want %q", oldName, got, newName)
				}
			}
		})
	}
}

func TestRPMNodePackageBaselineIncludesMinimalNodePackages(t *testing.T) {
	constants := GetConfigConstants()
	for _, osCode := range []string{"el8", "el9", "el10"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osName:    osCode + ".x86_64",
				osCode:    osCode,
				arch:      "x86_64",
				constants: constants,
			}
			funcs := g.getFuncMap()

			nodePackage1 := funcs["getNodePackage1"].(func() string)()
			nodePackage2 := funcs["getNodePackage2"].(func() string)()
			nodePackage3 := funcs["getNodePackage3"].(func() string)()

			for _, pkg := range []string{
				"sudo", "curl", "zstd", "tzdata", "glibc-langpack-en", "less", "iproute",
				"iputils", "nmap-ncat", "procps-ng", "util-linux", "tar", "gzip", "xz",
				"psmisc", "logrotate",
			} {
				if !containsToken(nodePackage1, pkg) && !containsToken(nodePackage2, pkg) && !containsToken(nodePackage3, pkg) {
					t.Fatalf("EL %s node package aliases missing %q:\nnode-package1=%q\nnode-package2=%q\nnode-package3=%q", osCode, pkg, nodePackage1, nodePackage2, nodePackage3)
				}
			}
		})
	}
}

func TestEL7NodePackage2IncludesIPRoute(t *testing.T) {
	g := &PigstyConfigGenerator{
		osName:    "el7.x86_64",
		osCode:    "el7",
		arch:      "x86_64",
		constants: GetConfigConstants(),
	}
	funcs := g.getFuncMap()

	nodePackage2 := funcs["getNodePackage2"].(func() string)()
	if !containsToken(nodePackage2, "iproute") {
		t.Fatalf("EL7 node-package2 missing iproute: %q", nodePackage2)
	}

	rendered := renderRPMTemplateForTest(t, "el7.x86_64", "el7")
	renderedNodePackage2 := renderedPackageAliasValue(rendered, "node-package2")
	if !containsToken(renderedNodePackage2, "iproute") {
		t.Fatalf("rendered EL7 node-package2 missing iproute: %q", renderedNodePackage2)
	}
}

func TestDebTemplateRendersBind9DNSUtils(t *testing.T) {
	rendered := renderDEBTemplateForTest(t, "u24.x86_64", "u24")

	required := []string{
		"bash,python3,sudo,acl,ca-certificates,openssl,curl,wget,lz4,zstd",
		"node-package2:           \"pv jq git make patch lsof less ncdu",
		"node-package3:           \"zlib1g libreadline-dev xz-utils locales",
	}
	for _, fragment := range required {
		if !strings.Contains(rendered, fragment) {
			t.Fatalf("rendered DEB config missing expected fragment: %q", fragment)
		}
	}
	for _, line := range strings.Split(rendered, "\n") {
		if strings.Contains(line, ",dnsutils,") || strings.Contains(line, " dnsutils ") {
			t.Fatalf("rendered DEB config contains legacy dnsutils token: %q", line)
		}
	}
}

func TestDebNodePackageBaselineIncludesMinimalNodePackages(t *testing.T) {
	constants := GetConfigConstants()
	for _, osCode := range []string{"d12", "d13", "u22", "u24", "u26"} {
		t.Run(osCode, func(t *testing.T) {
			g := &PigstyConfigGenerator{
				osName:    osCode + ".x86_64",
				osCode:    osCode,
				arch:      "x86_64",
				constants: constants,
			}
			funcs := g.getFuncMap()

			nodePackage1 := funcs["getDebNodePackage1"].(func() string)()
			nodePackage2 := funcs["getNodePackage2"].(func() string)()
			nodePackage3 := funcs["getNodePackage3"].(func() string)()

			for _, pkg := range []string{
				"sudo", "curl", "zstd", "tzdata", "locales", "less", "iproute2",
				"iputils-ping", "netcat-openbsd", "procps", "util-linux", "tar", "gzip",
				"xz-utils", "psmisc", "logrotate",
			} {
				if !containsToken(nodePackage1, pkg) && !containsToken(nodePackage2, pkg) && !containsToken(nodePackage3, pkg) {
					t.Fatalf("DEB %s node package aliases missing %q:\nnode-package1=%q\nnode-package2=%q\nnode-package3=%q", osCode, pkg, nodePackage1, nodePackage2, nodePackage3)
				}
			}
		})
	}
}

func renderRPMTemplateForTest(t *testing.T, osName, osCode string) string {
	t.Helper()
	return renderConfigTemplateForTest(t, osName, osCode)
}

func renderDEBTemplateForTest(t *testing.T, osName, osCode string) string {
	t.Helper()
	return renderConfigTemplateForTest(t, osName, osCode)
}

func renderConfigTemplateForTest(t *testing.T, osName, osCode string) string {
	t.Helper()
	g := NewPigstyConfigGenerator(nil, osName, false)
	if g.osCode != osCode {
		t.Fatalf("platform %s has OS code %s, want %s", osName, g.osCode, osCode)
	}
	data := g.buildTemplateData(map[string]*ExtensionData{}, nil, map[int]map[string]*CategoryPkgList{}, nil)
	rendered, err := g.renderConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	return rendered
}

func nodePackagesDefaultLines(rendered string) []string {
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		if line != "node_packages_default:" {
			continue
		}
		var packages []string
		for _, candidate := range lines[i+1:] {
			if !strings.HasPrefix(candidate, "  - ") {
				break
			}
			packages = append(packages, strings.TrimPrefix(candidate, "  - "))
		}
		return packages
	}
	return nil
}

func commaPackages(lines ...string) []string {
	var tokens []string
	for _, line := range lines {
		for _, token := range strings.Split(line, ",") {
			token = strings.TrimSpace(token)
			if token != "" {
				tokens = append(tokens, token)
			}
		}
	}
	return tokens
}

func fieldPackages(groups ...string) []string {
	var tokens []string
	for _, group := range groups {
		tokens = append(tokens, strings.Fields(group)...)
	}
	return tokens
}

func renderedPackageAliasValue(rendered, alias string) string {
	prefix := alias + ":"
	for _, line := range strings.Split(rendered, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			parts := strings.SplitN(line, "\"", 3)
			if len(parts) >= 3 {
				return parts[1]
			}
		}
	}
	return ""
}

func renderedRepoUpstreamLine(rendered, name string) string {
	prefix := "- { name: " + name
	for _, line := range strings.Split(rendered, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func assertContainsAllExcept(t *testing.T, current, legacy []string, except string) {
	t.Helper()
	currentSet := tokenSet(current)
	for _, token := range legacy {
		if token == except {
			continue
		}
		if !currentSet[token] {
			t.Fatalf("package list removed legacy package %q; current=%q", token, strings.Join(current, " "))
		}
	}
}

func assertNoToken(t *testing.T, current []string, token string) {
	t.Helper()
	if tokenSet(current)[token] {
		t.Fatalf("package list still contains removable package %q; current=%q", token, strings.Join(current, " "))
	}
}

func tokenSet(tokens []string) map[string]bool {
	set := make(map[string]bool, len(tokens))
	for _, token := range tokens {
		set[token] = true
	}
	return set
}

func containsToken(s, token string) bool {
	for _, field := range strings.Fields(s) {
		if field == token {
			return true
		}
	}
	return false
}

func TestConfigConstantsIncludeBabelfishAlias(t *testing.T) {
	constants := GetConfigConstants()
	for _, mapping := range constants.PGSQLExoticMap {
		if mapping.Key != "babelfish" {
			continue
		}
		if mapping.RPM != "babelfish-$v" {
			t.Fatalf("babelfish RPM alias = %q", mapping.RPM)
		}
		if mapping.DEB != "babelfish-$v" {
			t.Fatalf("babelfish DEB alias = %q", mapping.DEB)
		}
		return
	}
	t.Fatal("babelfish mapping not found in PGSQLExoticMap")
}

func TestConfigConstantsIncludeAgensAndPgEdgeAlias(t *testing.T) {
	constants := GetConfigConstants()
	expected := map[string]PackageMapping{
		"agensgraph": {
			Key: "agensgraph",
			RPM: "agensgraph-$v",
			DEB: "agensgraph-$v",
		},
		"pgedge": {
			Key: "pgedge",
			RPM: "pgedge-$v",
			DEB: "pgedge-$v",
		},
	}

	found := make(map[string]PackageMapping)
	for _, mapping := range constants.PGSQLExoticMap {
		if _, ok := expected[mapping.Key]; ok {
			found[mapping.Key] = mapping
		}
	}

	for key, want := range expected {
		got, ok := found[key]
		if !ok {
			t.Fatalf("%s mapping not found in PGSQLExoticMap", key)
		}
		if got.RPM != want.RPM {
			t.Fatalf("%s RPM alias = %q, want %q", key, got.RPM, want.RPM)
		}
		if got.DEB != want.DEB {
			t.Fatalf("%s DEB alias = %q, want %q", key, got.DEB, want.DEB)
		}
	}
}

func TestConfigConstantsIncludePolarDBAlias(t *testing.T) {
	constants := GetConfigConstants()
	expected := map[string]PackageMapping{
		"polardb": {
			Key: "polardb",
			RPM: "polardb-$v",
			DEB: "polardb-$v",
		},
	}

	found := make(map[string]PackageMapping)
	for _, mapping := range constants.PGSQLExoticMap {
		if _, ok := expected[mapping.Key]; ok {
			found[mapping.Key] = mapping
		}
	}

	for key, want := range expected {
		got, ok := found[key]
		if !ok {
			t.Fatalf("%s mapping not found in PGSQLExoticMap", key)
		}
		if got.RPM != want.RPM {
			t.Fatalf("%s RPM alias = %q, want %q", key, got.RPM, want.RPM)
		}
		if got.DEB != want.DEB {
			t.Fatalf("%s DEB alias = %q, want %q", key, got.DEB, want.DEB)
		}
	}
}

func TestConfigConstantsIncludeOrioleVersionTemplate(t *testing.T) {
	constants := GetConfigConstants()
	for _, mapping := range constants.PGSQLExoticMap {
		if mapping.Key != "orioledb" {
			continue
		}
		if mapping.RPM != "orioledb-$v" {
			t.Fatalf("oriole RPM alias = %q", mapping.RPM)
		}
		if mapping.DEB != "orioledb-$v" {
			t.Fatalf("oriole DEB alias = %q", mapping.DEB)
		}
		return
	}
	t.Fatal("oriole mapping not found in PGSQLExoticMap")
}

func TestConfigConstantsIncludeCloudberryFullPackageAlias(t *testing.T) {
	constants := GetConfigConstants()
	for _, mapping := range constants.PGSQLExoticMap {
		if mapping.Key != "cloudberry" {
			continue
		}
		want := "cloudberry cloudberry-backup cloudberry-pxf"
		if mapping.RPM != want {
			t.Fatalf("cloudberry RPM alias = %q, want %q", mapping.RPM, want)
		}
		if mapping.DEB != want {
			t.Fatalf("cloudberry DEB alias = %q, want %q", mapping.DEB, want)
		}
		return
	}
	t.Fatal("cloudberry mapping not found in PGSQLExoticMap")
}

func TestConfigConstantsIncludePgTDEAlias(t *testing.T) {
	constants := GetConfigConstants()
	for _, mapping := range constants.PGSQLExoticMap {
		if mapping.Key != "pgtde" {
			continue
		}
		if mapping.RPM != "pgtde-$v,pgtde-$v-contrib" {
			t.Fatalf("pgtde RPM alias = %q", mapping.RPM)
		}
		if mapping.DEB != "pgtde-$v pgtde-$v-contrib" {
			t.Fatalf("pgtde DEB alias = %q", mapping.DEB)
		}
		return
	}
	t.Fatal("pgtde mapping not found in PGSQLExoticMap")
}

func TestConfigConstantsIncludePgHardstorageToolAlias(t *testing.T) {
	constants := GetConfigConstants()
	expected := map[string]PackageMapping{
		"pg-hardstorage": {
			Key: "pg-hardstorage",
			RPM: "pg-hardstorage",
			DEB: "pg-hardstorage",
		},
		"pg_hardstorage": {
			Key: "pg_hardstorage",
			RPM: "pg-hardstorage",
			DEB: "pg-hardstorage",
		},
	}

	found := make(map[string]PackageMapping)
	for _, mapping := range constants.PGSQLUtilMap {
		if _, ok := expected[mapping.Key]; ok {
			found[mapping.Key] = mapping
		}
	}

	for key, want := range expected {
		got, ok := found[key]
		if !ok {
			t.Fatalf("%s mapping not found in PGSQLUtilMap", key)
		}
		if got.RPM != want.RPM {
			t.Fatalf("%s RPM alias = %q, want %q", key, got.RPM, want.RPM)
		}
		if got.DEB != want.DEB {
			t.Fatalf("%s DEB alias = %q, want %q", key, got.DEB, want.DEB)
		}
	}
}

func TestTemplatesIncludeAgensAndPgEdgeHomeMap(t *testing.T) {
	rpm := renderRPMTemplateForTest(t, "el9.x86_64", "el9")
	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")
	required := []string{
		"agens:  '/usr/agens-$v'",
		"gpsql:  '/usr/cloudberry'",
		"polar:  '/usr/polar-$v'",
		"pgedge: '/usr/pgedge-$v'",
	}
	for _, fragment := range required {
		if !strings.Contains(rpm, fragment) {
			t.Fatalf("rpm rendered config missing expected home map fragment: %q", fragment)
		}
		if !strings.Contains(deb, fragment) {
			t.Fatalf("deb rendered config missing expected home map fragment: %q", fragment)
		}
	}
}

func TestRenderedTemplatesIncludePolarDBPackageMap(t *testing.T) {
	for name, rendered := range map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	} {
		for _, fragment := range []string{
			`polardb:                 "polardb-$v"`,
			`polar:  '/usr/polar-$v'`,
		} {
			if !strings.Contains(rendered, fragment) {
				t.Fatalf("%s rendered template missing expected PolarDB fragment: %q", name, fragment)
			}
		}
		for _, fragment := range []string{
			`polardb-for-postgresql`,
			`PolarDB"`,
			`polar:  '/u01/polardb_pg_17'`,
			`polar:  '/usr/polar-17'`,
			`polar:                   "polardb-$v"`,
			`oracle:`,
			`'/u01/polardb_pg'`,
		} {
			if strings.Contains(rendered, fragment) {
				t.Fatalf("%s rendered template still contains old PolarDB fragment: %q", name, fragment)
			}
		}
	}
}

func TestRenderedPG19OnlyKernelPackageAliases(t *testing.T) {
	suffixes := strings.Fields("pgtde mysql babelfish spock documentdb postgis anon vchord vector wal2json cron lolor snowflake pgaudit pg-stat-monitor set-user credcheck")
	for _, platform := range db.SupportedOSPlatforms() {
		code, _, _ := strings.Cut(platform, ".")
		sep := ","
		if !strings.HasPrefix(code, "el") {
			sep = " "
		}
		conf := strings.Join(strings.Fields(renderConfigTemplateForTest(t, platform, code)), " ")
		for _, alias := range []string{"openhalo", "openhalodb"} {
			if strings.Contains(conf, alias+`: "openhalodb-$v"`) != (code != "el8") {
				t.Errorf("%s has incorrect availability for %s", platform, alias)
			}
		}
		for _, alias := range []string{"openhalo-19", "openhalo19"} {
			if strings.Contains(conf, alias+":") {
				t.Errorf("%s should not emit versioned alias %s", platform, alias)
			}
		}
		if strings.Contains(conf, "mysql: '/usr/halo-$v'") != (code != "el8") ||
			strings.Contains(conf, "/usr/halo-19") {
			t.Errorf("%s has incorrect OpenHalo prefix", platform)
		}
		if code == "el8" {
			if strings.Contains(conf, "mimus") {
				t.Errorf("%s advertises Mimus packages", platform)
			}
			continue
		}
		for _, want := range []string{
			"mimus: '/usr/mimus-$v'",
			`mimus: "mimus-$v` + sep + `mimus-$v-contrib"`,
			`mimus-extra: "mimus-$v-` + strings.Join(suffixes, sep+"mimus-$v-") + `"`,
		} {
			if !strings.Contains(conf, want) {
				t.Errorf("%s missing %s", platform, want)
			}
		}
		if strings.Contains(conf, "/usr/mimus-19") || strings.Contains(conf, "mimus-19") {
			t.Errorf("%s still pins Mimus aliases to 19", platform)
		}
	}
}

func TestRenderedTemplatesIncludePgTDEPackageMap(t *testing.T) {
	tests := map[string]struct {
		rendered string
		want     string
	}{
		"rpm": {rendered: renderRPMTemplateForTest(t, "el9.x86_64", "el9"), want: `pgtde: "pgtde-$v,pgtde-$v-contrib"`},
		"deb": {rendered: renderDEBTemplateForTest(t, "u24.x86_64", "u24"), want: `pgtde: "pgtde-$v pgtde-$v-contrib"`},
	}

	for name, tt := range tests {
		found := false
		for _, line := range strings.Split(tt.rendered, "\n") {
			if strings.Join(strings.Fields(line), " ") == tt.want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s rendered template missing expected pgTDE alias: %q", name, tt.want)
		}
	}
}

func TestDebTemplateUbuntuRepoSuffixesMatchRepoName(t *testing.T) {
	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")
	required := []string{
		"name: updates        ,description: 'Ubuntu Updates'     ,module: node    ,releases: [         22,24,26] ,arch: [x86_64         ] ,baseurl: { default: 'https://mirrors.edge.kernel.org/ubuntu/ ${distro_codename}-updates",
		"name: backports      ,description: 'Ubuntu Backports'   ,module: node    ,releases: [         22,24,26] ,arch: [x86_64         ] ,baseurl: { default: 'https://mirrors.edge.kernel.org/ubuntu/ ${distro_codename}-backports",
		"name: security       ,description: 'Ubuntu Security'    ,module: node    ,releases: [         22,24,26] ,arch: [x86_64         ] ,baseurl: { default: 'https://mirrors.edge.kernel.org/ubuntu/ ${distro_codename}-security",
		"name: updates        ,description: 'Ubuntu Updates'     ,module: node    ,releases: [         22,24,26] ,arch: [        aarch64] ,baseurl: { default: 'http://ports.ubuntu.com/ubuntu-ports/ ${distro_codename}-updates",
		"name: backports      ,description: 'Ubuntu Backports'   ,module: node    ,releases: [         22,24,26] ,arch: [        aarch64] ,baseurl: { default: 'http://ports.ubuntu.com/ubuntu-ports/ ${distro_codename}-backports",
		"name: security       ,description: 'Ubuntu Security'    ,module: node    ,releases: [         22,24,26] ,arch: [        aarch64] ,baseurl: { default: 'http://ports.ubuntu.com/ubuntu-ports/ ${distro_codename}-security",
	}
	for _, fragment := range required {
		if !strings.Contains(deb, fragment) {
			t.Fatalf("deb config missing expected fragment: %q", fragment)
		}
	}
}

func TestPGDGChinaMirrorContract(t *testing.T) {
	rpm := renderRPMTemplateForTest(t, "el9.x86_64", "el9")
	var yumCount int
	for _, line := range strings.Split(rpm, "\n") {
		const defaultPrefix = "default: 'https://download.postgresql.org/pub/repos/yum/"
		defaultIndex := strings.Index(line, defaultPrefix)
		if defaultIndex < 0 {
			continue
		}
		// China RPM entries lead with the confirmed Tencent Cloud PGDG mirror and
		// retain the established Pigsty fallback for compatibility.
		pathAndRest := line[defaultIndex+len(defaultPrefix):]
		pathEnd := strings.IndexByte(pathAndRest, '\'')
		if pathEnd < 0 {
			t.Fatalf("PGDG YUM default URL is malformed: %q", line)
		}
		path := pathAndRest[:pathEnd]
		want := "china: 'https://mirrors.cloud.tencent.com/postgresql/repos/yum/" + path +
			" https://repo.pigsty.cc/yum/pgdg/" + path + "'"
		if !strings.Contains(line, want) {
			t.Fatalf("PGDG YUM China route mismatch: got %q, want fragment %q", line, want)
		}
		yumCount++
	}
	if yumCount == 0 {
		t.Fatal("rendered RPM config contains no PGDG repositories")
	}

	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")
	stable := "china: 'https://mirrors.cloud.tencent.com/postgresql/repos/apt/ ${distro_codename}-pgdg main'"

	if !strings.Contains(deb, stable) {
		t.Fatalf("rendered DEB config missing PGDG China mirror %q", stable)
	}
	if strings.Contains(deb, "-pgdg-testing") || strings.Contains(rpm, "/testing/19/") {
		t.Fatal("released PG19 must not retain beta repository definitions")
	}
}

func TestGeneratedConfigOmitsRetiredClickHouseServer(t *testing.T) {
	for family, rendered := range map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "d12.x86_64", "d12"),
	} {
		repositories, err := repo.ParseCatalog([]byte(rendered), family)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range repositories {
			if r.Name == "clickhouse" || r.Module == "click" {
				t.Errorf("%s config includes retired repository %q in module %q", family, r.Name, r.Module)
			}
		}
		if alias := renderedPackageAliasValue(rendered, "clickhouse"); alias != "" {
			t.Errorf("%s config includes retired clickhouse package alias %q", family, alias)
		}
	}
}

func TestDebTemplateRepoReleaseCompatibility(t *testing.T) {
	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")
	required := []string{
		"name: pigsty-local   ,description: 'Pigsty Local'       ,module: local   ,releases: [11,12,13,22,24,26]",
		"name: pigsty-pgsql   ,description: 'Pigsty PgSQL'       ,module: pgsql   ,releases: [11,12,13,22,24,26]",
		"name: base           ,description: 'Ubuntu Basic'       ,module: node    ,releases: [         22,24,26] ,arch: [x86_64",
		"name: base           ,description: 'Ubuntu Basic'       ,module: node    ,releases: [         22,24,26] ,arch: [        aarch64]",
		"name: pgdg           ,description: 'PGDG'               ,module: pgsql   ,releases: [11,12,13,22,24,26]",
		"name: timescaledb    ,description: 'TimescaleDB'        ,module: extra   ,releases: [11,12,13,22,24,26]",
		"name: citus          ,description: 'Citus'              ,module: extra   ,releases: [11,12,   22      ]",
		"name: percona        ,description: 'Percona TDE'        ,module: percona ,releases: [   12,13,22,24,26]",
		"name: groonga        ,description: 'Groonga Ubuntu'     ,module: groonga ,releases: [         22,24   ]",
		"name: mysql          ,description: 'MySQL 8.4 LTS'      ,module: mysql   ,releases: [   12,13,22,24   ] ,arch: [x86_64         ]",
		"name: pxb84          ,description: 'Percona XtraBackup' ,module: mysql   ,releases: [   12,13,22,24,26]",
		"name: mongo          ,description: 'MongoDB'            ,module: mongo   ,releases: [   12,   22,24   ]",
		"name: redis          ,description: 'Redis'              ,module: redis   ,releases: [11,12,   22,24,26]",
		"name: llvm           ,description: 'LLVM'               ,module: llvm    ,releases: [11,12,13,22,24,26]",
		"name: haproxyd       ,description: 'Haproxy Debian'     ,module: haproxy ,releases: [   12            ]",
		"${distro_codename}-backports-3.2 main",
		"name: haproxyu       ,description: 'Haproxy Ubuntu'     ,module: haproxy ,releases: [            24,26]",
		"vbernat/haproxy-3.2/ubuntu/",
		"name: grafana        ,description: 'Grafana'            ,module: grafana ,releases: [11,12,13,22,24,26]",
		"name: kubernetes     ,description: 'Kubernetes'         ,module: kube    ,releases: [11,12,13,22,24,26]",
		"name: gitlab-ee      ,description: 'Gitlab EE'          ,module: gitlab  ,releases: [11,12,13,22,24   ]",
		"name: gitlab-ce      ,description: 'Gitlab CE'          ,module: gitlab  ,releases: [11,12,13,22,24   ]",
	}
	for _, fragment := range required {
		if !strings.Contains(deb, fragment) {
			t.Fatalf("deb config missing expected compatibility fragment: %q", fragment)
		}
	}

	forbidden := []string{
		"name: wiltondb",
		"repo.percona.com/ppg-18.3",
		"vbernat/haproxy-3.1",
		"${distro_codename}-backports-3.1",
	}
	for _, fragment := range forbidden {
		if strings.Contains(deb, fragment) {
			t.Fatalf("deb config still contains incompatible repo fragment: %q", fragment)
		}
	}
}

func TestRPMTemplateEL10RepoReleaseCompatibility(t *testing.T) {
	rpm := renderRPMTemplateForTest(t, "el10.x86_64", "el10")
	required := []string{
		"name: timescaledb    ,description: 'TimescaleDB'        ,module: extra   ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
		"name: mysql          ,description: 'MySQL 8.4 LTS'      ,module: mysql   ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
		"name: mysql-tools    ,description: 'MySQL 8.4 Tools'    ,module: mysql   ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
		"name: pxb84          ,description: 'Percona XtraBackup' ,module: mysql   ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
		"name: mongo          ,description: 'MongoDB'            ,module: mongo   ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
		"name: gitlab-ee      ,description: 'Gitlab EE'          ,module: gitlab  ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
		"name: gitlab-ce      ,description: 'Gitlab CE'          ,module: gitlab  ,releases: [8,9,10] ,arch: [x86_64, aarch64]",
	}
	for _, fragment := range required {
		if !strings.Contains(rpm, fragment) {
			t.Fatalf("rpm config missing expected EL10 repo fragment: %q", fragment)
		}
	}

	forbidden := []string{
		"name: timescaledb    ,description: 'TimescaleDB'        ,module: extra   ,releases: [8,9   ] ,arch: [x86_64, aarch64]",
		"name: timescaledb    ,description: 'TimescaleDB'        ,module: extra   ,releases: [   10] ,arch: [x86_64         ]",
	}
	for _, fragment := range forbidden {
		if strings.Contains(rpm, fragment) {
			t.Fatalf("rpm config still advertises unsupported EL10 TimescaleDB arch: %q", fragment)
		}
	}
}

func TestRPMTemplateReplacementReposOptOutOfModularFiltering(t *testing.T) {
	rpm := renderRPMTemplateForTest(t, "el9.x86_64", "el9")
	repos := map[string]string{
		"nginx":   "name: nginx          ,description: 'Nginx Repo'         ,module: nginx   ,releases: [8,9,10] ,arch: [x86_64, aarch64] ,baseurl: { default: 'https://nginx.org/packages/rhel/$releasever/$basearch/' } ,meta: { module_hotfixes: 1 }",
		"percona": "name: percona        ,description: 'Percona TDE'        ,module: percona ,releases: [8,9,10] ,arch: [x86_64, aarch64] ,baseurl: { default: 'https://repo.percona.com/ppg-18.4/yum/release/$releasever/RPMS/$basearch'  } ,meta: { module_hotfixes: 1 }",
		"mysql":   "name: mysql          ,description: 'MySQL 8.4 LTS'      ,module: mysql   ,releases: [8,9,10] ,arch: [x86_64, aarch64] ,baseurl: { default: 'https://repo.mysql.com/yum/mysql-8.4-community/el/$releasever/$basearch/'       ,china: 'https://mirrors.ustc.edu.cn/mysql-repo/yum/mysql-8.4-community/el/$releasever/$basearch/' } ,meta: { module_hotfixes: 1 }",
		"redis":   "name: redis          ,description: 'Redis'              ,module: redis   ,releases: [8,9,10] ,arch: [x86_64, aarch64] ,baseurl: { default: 'https://rpmfind.net/linux/remi/enterprise/$releasever/redis72/$basearch/' } ,meta: { module_hotfixes: 1 }",
	}
	for name, repo := range repos {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(rpm, repo) {
				t.Fatalf("rpm %s repository must declare module_hotfixes: %q", name, repo)
			}
		})
	}
}

func TestCurrentRepositoryVersionContract(t *testing.T) {
	rpm := renderRPMTemplateForTest(t, "el9.x86_64", "el9")
	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")
	required := map[string][]string{
		"rpm": {
			"https://mirrors.cloud.tencent.com/grafana/yum/rpm/",
			"https://pkgs.k8s.io/core:/stable:/v1.36/rpm/",
			"https://mirrors.ustc.edu.cn/kubernetes/core:/stable:/v1.36/rpm/",
		},
		"deb": {
			"https://pkgs.k8s.io/core:/stable:/v1.36/deb/ /",
			"https://mirrors.ustc.edu.cn/kubernetes/core:/stable:/v1.36/deb/ /",
		},
	}
	templates := map[string]string{"rpm": rpm, "deb": deb}
	for kind, fragments := range required {
		for _, fragment := range fragments {
			if !strings.Contains(templates[kind], fragment) {
				t.Errorf("%s template missing current repository fragment %q", kind, fragment)
			}
		}
	}

	for _, fragment := range []string{
		"core:/stable:/v1.33/rpm/",
		"core:/stable:/v1.33/deb/",
		"china: 'https://mirrors.cloud.tencent.com/grafana/yum/'",
	} {
		if strings.Contains(rpm, fragment) || strings.Contains(deb, fragment) {
			t.Errorf("generated templates still contain obsolete repository fragment %q", fragment)
		}
	}
}

func TestRenderedTemplatesEndWithNewline(t *testing.T) {
	for name, rendered := range map[string]string{
		"rpm": renderRPMTemplateForTest(t, "el9.x86_64", "el9"),
		"deb": renderDEBTemplateForTest(t, "u24.x86_64", "u24"),
	} {
		if !strings.HasSuffix(rendered, "\n") {
			t.Fatalf("%s rendered config must end with a newline", name)
		}
	}
}

func TestDebTemplateUbuntu20Removed(t *testing.T) {
	deb := renderDEBTemplateForTest(t, "u24.x86_64", "u24")
	releaseWith20 := regexp.MustCompile(`releases:\s*\[[^]]*\b20\b`)
	if match := releaseWith20.FindString(deb); match != "" {
		t.Fatalf("deb config still includes Ubuntu 20.04 in repo releases: %q", match)
	}

	if _, ok := GetConfigConstants().DistroAdhocPkg["u20"]; ok {
		t.Fatal("DistroAdhocPkg still includes u20 bootstrap packages")
	}
}

func TestDebTemplateDebianChinaComponents(t *testing.T) {
	deb := renderDEBTemplateForTest(t, "d12.x86_64", "d12")
	required := []string{
		"name: base           ,description: 'Debian Basic'       ,module: node    ,releases: [11,12,13         ] ,arch: [x86_64, aarch64] ,baseurl: { default: 'http://deb.debian.org/debian/ ${distro_codename} main non-free-firmware'                                  ,china: 'https://mirrors.cloud.tencent.com/debian/ ${distro_codename} main non-free-firmware' }",
		"name: updates        ,description: 'Debian Updates'     ,module: node    ,releases: [11,12,13         ] ,arch: [x86_64, aarch64] ,baseurl: { default: 'http://deb.debian.org/debian/ ${distro_codename}-updates main non-free-firmware'                          ,china: 'https://mirrors.cloud.tencent.com/debian/ ${distro_codename}-updates main non-free-firmware' }",
		"name: security       ,description: 'Debian Security'    ,module: node    ,releases: [11,12,13         ] ,arch: [x86_64, aarch64] ,baseurl: { default: 'http://security.debian.org/debian-security ${distro_codename}-security main non-free-firmware'            ,china: 'https://mirrors.cloud.tencent.com/debian-security/ ${distro_codename}-security main non-free-firmware' }",
	}
	for _, fragment := range required {
		if !strings.Contains(deb, fragment) {
			t.Fatalf("deb config missing expected Debian china fragment: %q", fragment)
		}
	}

	forbidden := []string{
		"china: 'https://mirrors.cloud.tencent.com/debian/ ${distro_codename} main restricted universe multiverse'",
		"china: 'https://mirrors.cloud.tencent.com/debian/ ${distro_codename}-updates main restricted universe multiverse'",
		"china: 'https://mirrors.cloud.tencent.com/debian-security/ ${distro_codename}-security main restricted universe multiverse'",
		"china: 'https://mirrors.cloud.tencent.com/debian/ ${distro_codename} main contrib non-free non-free-firmware'",
		"china: 'https://mirrors.cloud.tencent.com/debian/ ${distro_codename}-updates main contrib non-free non-free-firmware'",
		"china: 'https://mirrors.cloud.tencent.com/debian-security/ ${distro_codename}-security main contrib non-free non-free-firmware'",
	}
	for _, fragment := range forbidden {
		if strings.Contains(deb, fragment) {
			t.Fatalf("deb config still contains invalid Debian/Ubuntu mixed components: %q", fragment)
		}
	}
}

func TestDefaultGroupsFollowPlatformPGVersion(t *testing.T) {
	for _, tc := range []struct {
		os, separator, wantDefault string
		wantPG19                   bool
	}{
		{"el8", "_", "stable", false},
		{"el9", "_", "new", true},
		{"u24", "-", "new", true},
	} {
		t.Run(tc.os, func(t *testing.T) {
			g := &PigstyConfigGenerator{osName: tc.os + ".x86_64", osCode: tc.os, arch: "x86_64", constants: GetConfigConstants()}
			data := g.buildTemplateData(nil, []string{"gis"}, map[int]map[string]*CategoryPkgList{
				18: {"gis": {Visible: "stable" + tc.separator + "18"}},
				19: {"gis": {Visible: "new" + tc.separator + "19"}},
			}, nil)
			rendered, err := g.renderConfig(data)
			if err != nil {
				t.Fatal(err)
			}
			if got := renderedPackageAliasValue(rendered, "pgsql-gis"); got != tc.wantDefault+tc.separator+"$v" {
				t.Fatalf("default group = %q, want %q", got, tc.wantDefault+tc.separator+"$v")
			}
			if got := renderedPackageAliasValue(rendered, "pg18-gis"); got != "stable"+tc.separator+"18" {
				t.Fatalf("PG18 group = %q, want %q", got, "stable"+tc.separator+"18")
			}
			if tc.wantPG19 {
				if got := renderedPackageAliasValue(rendered, "pg19-gis"); got != "new"+tc.separator+"19" {
					t.Fatalf("PG19 group missing: %q", got)
				}
			} else if renderedPackageAliasValue(rendered, "pg19") != "" || renderedPackageAliasValue(rendered, "pg19-gis") != "" {
				t.Fatal("EL8 configuration must not generate PG19 aliases")
			}
			if renderedPackageAliasValue(rendered, "pg14") != "" {
				t.Fatal("retired PG14 alias was generated")
			}
		})
	}
}

func TestIvorySQLPackageAlias(t *testing.T) {
	for _, platform := range []string{"el9.aarch64", "u24.x86_64"} {
		code, _, _ := strings.Cut(platform, ".")
		config := renderConfigTemplateForTest(t, platform, code)
		alias := renderedPackageAliasValue(config, "ivorysql")
		for _, pg := range []string{"18", "19"} {
			want := "ivorysql-" + pg + " ivorysql-" + pg + "-contrib"
			if got := strings.ReplaceAll(alias, "$v", pg); got != want {
				t.Errorf("%s PG%s ivorysql = %q, want %q", platform, pg, got, want)
			}
		}
		for _, retired := range []string{"ivorysql18", "ivorysql19"} {
			if renderedPackageAliasValue(config, retired) != "" {
				t.Errorf("%s has retired alias %s", platform, retired)
			}
		}
	}
}
