package testhelpers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// NewMockArchivesVersionsServer provides a server that loads and returns a static xml
// content that mimic real data exposed by official scylla downloads page.
func NewMockArchivesVersionsServer(t *testing.T, statusCode int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			if strings.HasSuffix(r.Header.Get("original-requested-path"), "downloads/scylla/relocatable/scylladb-2025.1/") {
				data, err := loadArchivesVersionsContents("../testdata/archives-versions.2025.1.xml")
				if err != nil {
					t.Errorf("expected no error but got %v", err)
				}
				w.Write(data)
				return
			}
			// serve 2025.2 data by default
			data, err := loadArchivesVersionsContents("../testdata/archives-versions.2025.2.xml")
			if err != nil {
				t.Errorf("expected no error but got %v", err)
			}
			w.Write(data)
		}
	}))
}

// NewMockScyllaVersionsServer provides a server that loads and returns a static json
// content that mimic real data exposed by scylla-versions api endpoint.
func NewMockScyllaVersionsServer(t *testing.T, statusCode int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			data, err := loadScyllaVersionsContents()
			if err != nil {
				t.Errorf("expected no error but got %v", err)
			}
			w.Write(data)
		}
	}))
}

// NewMockDownloadArchiveServer provides a server that returns the name of the archive file requested on 200 status.
func NewMockDownloadArchiveServer(t *testing.T, statusCode int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			archiveName := filepath.Base(r.Header.Get("original-requested-path"))
			w.Write([]byte(archiveName))
		}
	}))
}

type mockRoundTripper struct {
	scyllaVersionsDownloadsURL   *url.URL
	archivesVersionsDownloadsURL *url.URL
	archivesFilesDownloadsURL    *url.URL
	next                         http.RoundTripper
}

// RoundTrip implements the http.RoundTripper interface. It intercepts the original
// requested path and inject into the request header for testing purpose. In addition
// it replace the original destination to a provided url.
func (m *mockRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Add("original-requested-path", r.URL.String())
	if r.URL.String() == "https://api.cloud.scylladb.com/deployment/scylla-versions" {
		r.URL = m.scyllaVersionsDownloadsURL
	} else if slices.Contains(
		[]string{
			"https://s3.amazonaws.com/downloads.scylladb.com?delimiter=/&prefix=downloads/scylla/relocatable/scylladb-2025.1/",
			"https://s3.amazonaws.com/downloads.scylladb.com?delimiter=/&prefix=downloads/scylla/relocatable/scylladb-2025.2/",
		}, r.URL.String()) {
		r.URL = m.archivesVersionsDownloadsURL
	} else if strings.HasPrefix(r.URL.String(), "https://s3.amazonaws.com/downloads.scylladb.com/downloads/scylla/relocatable") && strings.HasSuffix(r.URL.String(), ".tar.gz") {
		r.URL = m.archivesFilesDownloadsURL
	}
	return m.next.RoundTrip(r)
}

// NewMockHTTPClientWithURL returns a http client with custom transport that evaluates and overrides the original
// request's destination to the provided appropriate test server url.
func NewMockHTTPClientWithURL(t *testing.T, scyllaVersionsDownloadsURLStr, archivesVersionsDownloadsURLStr, archivesFilesDownloadsURLStr string) *http.Client {
	scyllaVersionsDownloadsURL, err := url.Parse(scyllaVersionsDownloadsURLStr)
	if err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	archivesVersionsDownloadsURL, err := url.Parse(archivesVersionsDownloadsURLStr)
	if err != nil {
		t.Errorf("expected no error but got %v", err)
	}
	archivesFilesDownloadsURL, err := url.Parse(archivesFilesDownloadsURLStr)
	if err != nil {
		t.Errorf("expected no error but got %v", err)
	}

	return &http.Client{
		Transport: &mockRoundTripper{
			scyllaVersionsDownloadsURL:   scyllaVersionsDownloadsURL,
			archivesVersionsDownloadsURL: archivesVersionsDownloadsURL,
			archivesFilesDownloadsURL:    archivesFilesDownloadsURL,
			next:                         http.DefaultTransport,
		},
	}
}

type MockAppService struct {
	ListAllArchiveVersionsFunc         func(ctx context.Context, out io.Writer) error
	ListArchiveVersionsGreaterThanFunc func(ctx context.Context, out io.Writer, version string) error
	ListArchiveVersionsLessThanFunc    func(ctx context.Context, out io.Writer, version string) error
	ListArchiveVersionsFromRangeFunc   func(ctx context.Context, out io.Writer, minVersion, maxVersion string) error
	DownloadArchiveFunc                func(ctx context.Context, out io.Writer, version string, arch string) error
}

func (m *MockAppService) ListAllArchiveVersions(ctx context.Context, out io.Writer) error {
	return m.ListAllArchiveVersionsFunc(ctx, out)
}

func (m *MockAppService) ListArchiveVersionsGreaterThan(ctx context.Context, out io.Writer, version string) error {
	return m.ListArchiveVersionsGreaterThanFunc(ctx, out, version)
}

func (m *MockAppService) ListArchiveVersionsLessThan(ctx context.Context, out io.Writer, version string) error {
	return m.ListArchiveVersionsLessThanFunc(ctx, out, version)
}

func (m *MockAppService) ListArchiveVersionsFromRange(ctx context.Context, out io.Writer, minVersion, maxVersion string) error {
	return m.ListArchiveVersionsFromRangeFunc(ctx, out, minVersion, maxVersion)
}

func (m *MockAppService) DownloadArchive(ctx context.Context, out io.Writer, version string, arch string) error {
	return m.DownloadArchiveFunc(ctx, out, version, arch)
}
