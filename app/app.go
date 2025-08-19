// Package app provides custom types and methods to fetch both cqlsh archives metadata
// from official downloads page and scylla cloud versions details which are used to
// download archive or display each release and its availability based on parameters.
package app

import (
	"context"
	"io"
	"net/http"
)

// Service is an interface which defines a set of available features provided by this program.
type Service interface {
	// ListAllArchiveVersions fetches all available cqlsh archives versions
	// and displays a well-formatted list on specified `out` media.
	ListAllArchiveVersions(ctx context.Context, out io.Writer) error

	// ListArchiveVersionsGreaterThan fetches available cqlsh archives versions greater than
	// specified `version` and displays a well-formatted list on specified `out` output.
	ListArchiveVersionsGreaterThan(ctx context.Context, out io.Writer, version string) error

	// ListArchiveVersionsLessThan fetches available cqlsh archives versions lesser than
	// specified `version` and displays a well-formatted list on specified `out` media.
	ListArchiveVersionsLessThan(ctx context.Context, out io.Writer, version string) error

	// ListArchiveVersionsFromRange fetches available cqlsh archives versions lesser than
	// specified `maxVersion` and greater than specified `minVersion` then displays them
	// into a well-formatted list on the specified `out` media.
	ListArchiveVersionsFromRange(ctx context.Context, out io.Writer, minVersion, maxVersion string) error

	// DownloadArchive downloads a given `version` of cqlsh archive and output the content
	// onto the specified `out` media. It returns a non-nil error in case of issue.
	DownloadArchive(ctx context.Context, out io.Writer, version string, arch string) error
}

// app is the core concrete object that implements the `Service` interface.
// It hass an http.Client used to fetch versions and download archive.
type app struct {
	client *http.Client
}

// New provides an instance of `App` object that satisfies `Service` interface.
func New(client *http.Client) Service {
	return &app{client: client}
}
