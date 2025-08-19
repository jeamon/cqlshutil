package app

import (
	"bytes"
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/jeamon/cqlshutil/testhelpers"
)

func TestDownloadArchive(t *testing.T) {
	cases := []struct {
		name           string
		statusCode     int
		version        string
		cpuArch        string
		outputMedia    *bytes.Buffer
		expectError    bool
		expectedOutput []byte
	}{
		{
			name:           "success 2025.1.0 version for arm64",
			statusCode:     http.StatusOK,
			version:        "2025.1.0",
			cpuArch:        "arm64",
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte("scylla-cqlsh-2025.1.0-0.20250325.9dca28d2b818.aarch64.tar.gz"),
		},
		{
			name:           "success 2025.1.0 version for x86_64",
			statusCode:     http.StatusOK,
			version:        "2025.1.0",
			cpuArch:        "amd64",
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte("scylla-cqlsh-2025.1.0-0.20250325.9dca28d2b818.x86_64.tar.gz"),
		},
		{
			name:           "success 2025.2.0~rc0 version for arm64",
			statusCode:     http.StatusOK,
			version:        "2025.2.0~rc0",
			cpuArch:        "arm64",
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte("scylla-cqlsh-2025.2.0~rc0-0.20250507.b3dbfaf27a47.aarch64.tar.gz"),
		},
		{
			name:           "inexistant 2025.3.0 version for arm64",
			statusCode:     http.StatusOK,
			version:        "2025.3.0",
			cpuArch:        "arm64",
			outputMedia:    &bytes.Buffer{},
			expectError:    true,
			expectedOutput: nil,
		},
		{
			name:           "fail on 404 from server",
			statusCode:     http.StatusNotFound,
			outputMedia:    &bytes.Buffer{},
			expectError:    true,
			expectedOutput: nil,
		},
		{
			name:           "fail on 500 from server",
			statusCode:     http.StatusInternalServerError,
			outputMedia:    &bytes.Buffer{},
			expectError:    true,
			expectedOutput: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			archiveFileDownloadServer := testhelpers.NewMockDownloadArchiveServer(t, tc.statusCode)
			defer archiveFileDownloadServer.Close()
			archiveVersionsServer := testhelpers.NewMockArchivesVersionsServer(t, tc.statusCode)
			defer archiveVersionsServer.Close()
			client := testhelpers.NewMockHTTPClientWithURL(t, "", archiveVersionsServer.URL, archiveFileDownloadServer.URL)

			app := New(client)
			err := app.DownloadArchive(context.Background(), tc.outputMedia, tc.version, tc.cpuArch)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(tc.outputMedia.Bytes(), tc.expectedOutput) {
				t.Errorf("expect %v but got %v", string(tc.expectedOutput), tc.outputMedia.String())
			}
		})
	}
}
