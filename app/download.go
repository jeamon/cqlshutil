package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
)

// DownloadArchive fetches available cqlsh versions to validate if requested `version` exists then
// proceeds to download the relevant archive file itself and directs the content into the specified
// `out` media. As each cqlsh version has an archive for only 2 different cpu architectures, it
// downloads the x86_64 file for non arm cpu architecture. An error is returned in case of any failure.
func (a *app) DownloadArchive(ctx context.Context, out io.Writer, version string, arch string) error {
	var archiveExtension string
	switch arch {
	case "arm64":
		archiveExtension = arm64Extension
	default:
		archiveExtension = x86and64Extension
	}

	archivesMetadata, err := a.getAllArchivesMetadata(ctx)
	if err != nil {
		return fmt.Errorf("failed to pre-fetch available archives metadata: %v", err)
	}

	var downloadLink string
	for _, am := range archivesMetadata {
		if am.version == version {
			downloadLink = am.link
			break
		}
	}

	if downloadLink == "" {
		return fmt.Errorf("specified archive version `%s` does not exist. use `%s list` to display all available versions", version, os.Args[0])
	}

	fullDownloadLink := downloadLink + archiveExtension
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullDownloadLink, http.NoBody)
	if err != nil {
		return fmt.Errorf("failed to build request: %v", err)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non successfull status code: %d", resp.StatusCode)
	}

	_, err = io.Copy(out, resp.Body)
	return err
}
