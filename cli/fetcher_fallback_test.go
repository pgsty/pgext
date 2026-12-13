/*
Copyright 2018-2025 Ruohang Feng <rh@vonng.com>
*/
package cli

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchRPMFallsBackToMirrorMetadata(t *testing.T) {
	primaryGzip := compressPrimaryFixture(t, "gzip")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/default/repodata/repomd.xml":
			http.NotFound(w, r)
		case "/mirror/repodata/repomd.xml":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<repomd xmlns="http://linux.duke.edu/metadata/repo">
  <data type="primary">
    <location href="repodata/primary.xml.gz"/>
  </data>
</repomd>`))
		case "/mirror/repodata/primary.xml.gz":
			_, _ = w.Write(primaryGzip)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	fetcher := NewFetcher(FetchOptions{})
	repo := &RepoMetadata{
		ID:          "el8.x86_64.pgnf15",
		Type:        "rpm",
		MetadataURL: server.URL + "/default/repodata/repomd.xml",
		MirrorURL:   server.URL + "/mirror/repodata/repomd.xml",
	}

	result := fetcher.fetchRPM(context.Background(), repo)
	if result.Error != nil {
		t.Fatalf("expected mirror fallback to succeed, got %v", result.Error)
	}
	if string(result.Data) != primaryXMLFixture {
		t.Fatalf("expected primary XML payload from mirror, got %q", result.Data)
	}
}

func TestFetchDEBRequiresUsableCache(t *testing.T) {
	for _, tc := range []struct {
		name              string
		size              int64
		force             bool
		status            int
		conditional, fail bool
	}{
		{"cached", 10, false, 304, true, false},
		{"missing body", 0, false, 304, false, true},
		{"unconditional", 10, true, 304, false, true},
		{"empty response", 10, false, 200, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("If-None-Match") != ""; got != tc.conditional {
					t.Errorf("conditional request = %t", got)
				}
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			result := NewFetcher(FetchOptions{Force: tc.force}).fetchDEB(context.Background(), &RepoMetadata{
				MetadataURL: server.URL, CachedSize: sql.NullInt64{Int64: tc.size, Valid: true},
				CachedETag: sql.NullString{String: `"version"`, Valid: true},
			})
			if (result.Error != nil) != tc.fail || result.Updated {
				t.Fatalf("unexpected result: %+v", result)
			}
		})
	}
}

func TestFetchTimeoutIncludesResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result := NewFetcher(FetchOptions{Timeout: 100 * time.Millisecond}).fetchDEB(ctx, &RepoMetadata{MetadataURL: server.URL})
	if !errors.Is(result.Error, context.DeadlineExceeded) || ctx.Err() != nil || result.Updated {
		t.Fatalf("expected request timeout before the parent deadline: %+v", result)
	}
}
