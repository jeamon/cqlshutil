package app

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
)

const (
	archivesDownloadBaseURL   = "https://s3.amazonaws.com/downloads.scylladb.com"
	scyllaVersionsAPIEndpoint = "https://api.cloud.scylladb.com/deployment/scylla-versions"
)

// archivesDownloadPageURLs holds a list of predefined urls pointing to archives download pages.
var archivesDownloadPageURLs = []string{
	"https://s3.amazonaws.com/downloads.scylladb.com?delimiter=/&prefix=downloads/scylla/relocatable/scylladb-2025.1/",
	"https://s3.amazonaws.com/downloads.scylladb.com?delimiter=/&prefix=downloads/scylla/relocatable/scylladb-2025.2/",
}

type archiveMetadata struct {
	version string // release version pulled from page
	link    string // download link without extension
}

// getArchivesMetadata orchestrates the downloading and parsing of contents from a given download
// page and returns the list of all archives version along their download link without extention.
func (a *app) getArchivesMetadata(ctx context.Context, url string) ([]archiveMetadata, error) {
	data, err := a.getDownloadPageContents(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to download content: %s", err)
	}
	metadata, err := parseDownloadedXMLContents(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse downloaded content: %s", err)
	}
	return metadata, nil
}

// getDownloadPageContents fetches all the content from a given official download page.
// The content is later injected into `parseDownloadedXMLContents` function for internal
// parsing in order to extract only cqlsh archives details such version and download link.
func (a *app) getDownloadPageContents(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %v", err)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non successfull status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	return body, nil
}

// DownloadsPageXMLContents represents the xml data structure fetched from the official downloads page.
type DownloadsPageXMLContents struct {
	XMLName  xml.Name             `xml:"ListBucketResult"`
	Contents []ArchiveXMLMetadata `xml:"Contents"`
}

// ArchiveXMLMetadata represents a child entry into the `DownloadsPageXMLContents` data structure.
type ArchiveXMLMetadata struct {
	Key string `xml:"Key"` // Specifies the archive filename and relative download link.
}

// parseDownloadedXMLContents processes an expected xml formatted data to extract
// all cqlsh archives metadata such as their release and direct download link.
// its returns a list without duplicate because each release comes with 2 archives,
// one for x86_64 and another for arm cpu architecture.
func parseDownloadedXMLContents(data []byte) ([]archiveMetadata, error) {
	var results DownloadsPageXMLContents
	if err := xml.NewDecoder(bytes.NewReader(data)).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode data as xml: %v", err)
	}

	// loop over the contents to extract archive details. using a map to remove duplicate entries.
	// each cqlsh archive comes for
	dedupMap := make(map[string]string)
	for _, c := range results.Contents {
		archivePath := c.Key
		archiveName := filepath.Base(c.Key)
		if after, found := strings.CutPrefix(archiveName, archiveNamePrefix); found {
			version, _, _ := strings.Cut(after, "-")
			archivePathWithoutExt := strings.TrimSuffix(strings.TrimSuffix(archivePath, x86and64Extension), arm64Extension)
			downloadURLWithoutExt := archivesDownloadBaseURL + "/" + archivePathWithoutExt
			dedupMap[version] = downloadURLWithoutExt
		}
	}

	// construct in ascending order based on version the list of archives details
	archivesMetadata := make([]archiveMetadata, 0, len(dedupMap))
	for version, link := range dedupMap {
		archivesMetadata = append(archivesMetadata, archiveMetadata{version, link})
	}

	sort.Slice(archivesMetadata, func(i, j int) bool {
		return archivesMetadata[i].version < archivesMetadata[j].version
	})

	return archivesMetadata, nil
}

// ScyllaVersionsJSONContent represents the JSON data fetched from scylla-versions API endpoint.
type ScyllaVersionsJSONContent struct {
	Data ScyllaVersionsData `json:"data"`
}

type ScyllaVersionsData struct {
	ScyllaVersions []ScyllaVersionAvailability `json:"scyllaVersions"`
}

// ScyllaVersionAvailability custom type to hold each extracted version and its availability.
type ScyllaVersionAvailability struct {
	Version      string `json:"version"`
	Availability string `json:"newCluster"`
}

// getScyllaVersions fetches scylla cloud versions. This data will later be parsed
// by `parseDownloadedJSONScyllaVersions` function to return a map containing each
// version and its availability information. The map data is finally used to check
// each cqlsh is finally release and its availability in ScyllaDB Cloud.
func (a *app) getScyllaVersions(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, scyllaVersionsAPIEndpoint, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %v", err)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non successfull status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	return body, nil
}

// parseDownloadedJSONScyllaVersion processes an expected json formatted data to extract
// all versions and their associated availability status then returns them as a map.
func parseDownloadedJSONScyllaVersions(data []byte) (map[string]string, error) {
	content := &ScyllaVersionsJSONContent{}
	if err := json.Unmarshal(data, content); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response body: %v", err)
	}

	m := make(map[string]string, len(content.Data.ScyllaVersions))
	for _, s := range content.Data.ScyllaVersions {
		m[s.Version] = s.Availability
	}
	return m, nil
}

type sourceData struct {
	archivesMetadata []archiveMetadata
	scyllaVersions   map[string]string
}

// getAllArchivesMetadataWithScyllaVersions calls `getAllArchivesMetadata` and `getScyllaVersions`
// to build and return a container of all availbale archives and scyalla cloud versions. This is
// used as source data for further filtering based on user provided parameters.
func (a *app) getAllArchivesMetadataWithScyllaVersions(ctx context.Context) (*sourceData, error) {
	allArchivesMetadata, err := a.getAllArchivesMetadata(ctx)
	if err != nil {
		return nil, err
	}

	scyllaVersionsJSON, err := a.getScyllaVersions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch scylla cloud versions: %v", err)
	}

	scyllaVersionsMap, err := parseDownloadedJSONScyllaVersions(scyllaVersionsJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to parse downloaded scylla cloud versions: %v", err)
	}

	return &sourceData{
		archivesMetadata: allArchivesMetadata,
		scyllaVersions:   scyllaVersionsMap,
	}, nil
}

// getAllArchivesMetadata fetches all archives details from some downloads pages
// pre-defined under `archivesDownloadPageURLs` variable. It returns a full list
// without duplicate entries of archives details along with any processing error.
func (a *app) getAllArchivesMetadata(ctx context.Context) ([]archiveMetadata, error) {
	var allArchivesVersions []archiveMetadata
	for _, url := range archivesDownloadPageURLs {
		releases, err := a.getArchivesMetadata(ctx, url)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch releases details from %q error: %v", url, err)
		}

		allArchivesVersions = append(allArchivesVersions, releases...)
	}
	return allArchivesVersions, nil
}
