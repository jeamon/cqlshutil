package app

import (
	"context"
	"fmt"
	"io"
	"strings"
)

const header = "VERSION\t\tCLOUD\n" // listing output header line

// ListAllArchiveVersions shows all available cqsh versions to download and whether
// each version is available into scylla cloud. It fetches those information from
// official Scylla download page and cloud version api endpoint. The results are
// displayed on the standard output. An error is returned in case of any failure.
func (a *app) ListAllArchiveVersions(ctx context.Context, out io.Writer) error {
	srcData, err := a.getAllArchivesMetadataWithScyllaVersions(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch source data: %v", err)
	}

	var sb strings.Builder
	sb.WriteString(header)
	for _, a := range srcData.archivesMetadata {
		cloudAvailability, found := srcData.scyllaVersions[a.version]
		if !found {
			cloudAvailability = "N/A"
		}
		sb.WriteString(fmt.Sprintf("%s\t%s\n", a.version, cloudAvailability))
	}
	_, err = fmt.Fprint(out, sb.String())
	return err
}

// ListArchiveVersionsGreaterThan shows all available cqsh versions to download which
// are greater than specified `version`. The information are displayed along with
// whether each version available into scylla cloud. It fetches those information from
// official Scylla download page and cloud version api endpoint. The results are displayed
// on the standard output. An error is returned in case of any failure.
func (a *app) ListArchiveVersionsGreaterThan(ctx context.Context, out io.Writer, version string) error {
	srcData, err := a.getAllArchivesMetadataWithScyllaVersions(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch source data: %v", err)
	}

	var sb strings.Builder
	sb.WriteString(header)
	for _, a := range srcData.archivesMetadata {
		if a.version <= version {
			continue
		}
		cloudAvailability, found := srcData.scyllaVersions[a.version]
		if !found {
			cloudAvailability = "N/A"
		}
		sb.WriteString(fmt.Sprintf("%s\t%s\n", a.version, cloudAvailability))
	}

	_, err = fmt.Fprint(out, sb.String())
	return err
}

// ListArchiveVersionsLessThan shows all available cqsh versions to download which
// are lesser than specified `version`. The information are displayed along with whether
// each version is available into scylla cloud. It fetches those information from official
// Scylla download page and cloud version api endpoint. The results are displayed on the
// standard output. An error is returned in case of any failure.
func (a *app) ListArchiveVersionsLessThan(ctx context.Context, out io.Writer, version string) error {
	srcData, err := a.getAllArchivesMetadataWithScyllaVersions(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch source data: %v", err)
	}

	var sb strings.Builder
	sb.WriteString(header)
	for _, a := range srcData.archivesMetadata {
		if a.version >= version {
			continue
		}
		cloudAvailability, found := srcData.scyllaVersions[a.version]
		if !found {
			cloudAvailability = "N/A"
		}
		sb.WriteString(fmt.Sprintf("%s\t%s\n", a.version, cloudAvailability))
	}

	_, err = fmt.Fprint(out, sb.String())
	return err
}

// ListArchiveVersionsFromRange shows all available cqsh versions to download which
// are strictly lesser than `maxVersion` and higher than `minVersion`. These details
// are displayed along with whether each version is available into scylla cloud.
// It works by fetching those details from some official Scylla downloads pages and
// cloud version api endpoint. An error is returned in case of any failure.
func (a *app) ListArchiveVersionsFromRange(ctx context.Context, out io.Writer, minVersion, maxVersion string) error {
	srcData, err := a.getAllArchivesMetadataWithScyllaVersions(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch source data: %v", err)
	}

	var sb strings.Builder
	sb.WriteString(header)
	for _, a := range srcData.archivesMetadata {
		if a.version <= minVersion || a.version >= maxVersion {
			continue
		}
		cloudAvailability, found := srcData.scyllaVersions[a.version]
		if !found {
			cloudAvailability = "N/A"
		}
		sb.WriteString(fmt.Sprintf("%s\t%s\n", a.version, cloudAvailability))
	}

	_, err = fmt.Fprint(out, sb.String())
	return err
}
