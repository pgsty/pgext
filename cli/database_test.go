package cli

import "testing"

func TestResolvePGURLDefaultsToPgextDatabase(t *testing.T) {
	t.Setenv("PGURL", "")

	got := ResolvePGURL("")
	want := "postgres:///pgext"

	if got != want {
		t.Fatalf("ResolvePGURL(\"\") = %q, want %q", got, want)
	}
}

func TestResolvePGURLPreservesExplicitConnections(t *testing.T) {
	t.Setenv("PGURL", "postgres:///envdb")

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "explicit simple database",
			in:   "catalog",
			want: "postgres:///catalog",
		},
		{
			name: "explicit URL",
			in:   "postgresql:///other",
			want: "postgresql:///other",
		},
		{
			name: "keyword value connection",
			in:   "host=/tmp port=5432 dbname=catalog user=postgres",
			want: "host=/tmp port=5432 dbname=catalog user=postgres",
		},
		{
			name: "environment fallback",
			in:   "",
			want: "postgres:///envdb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolvePGURL(tt.in)
			if got != tt.want {
				t.Fatalf("ResolvePGURL(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSanitizeURL(t *testing.T) {
	for _, tc := range []struct{ dsn, want string }{
		{"postgresql://reader:example-password@db.example:5544/catalog?application_name=private-label", "catalog@db.example:5544"},
		{"host=/tmp port=5432 dbname=catalog user=reader password='test password' options='-c application_name=private-label'", "catalog@localhost"},
		{"postgresql://db.example:bad-port/catalog", "***"},
	} {
		if got := SanitizeURL(tc.dsn); got != tc.want {
			t.Errorf("connection display = %q, want %q", got, tc.want)
		}
	}
}
