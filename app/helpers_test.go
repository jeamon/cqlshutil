package app

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/jeamon/cqlshutil/testhelpers"
)

func TestGetDownloadPageContents(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		expectNilData bool
		expectError   bool
	}{
		{
			name:          "success with 200 status",
			statusCode:    http.StatusOK,
			expectNilData: false,
			expectError:   false,
		},
		{
			name:          "failure with 404 status",
			statusCode:    http.StatusNotFound,
			expectNilData: true,
			expectError:   true,
		},
		{
			name:          "failure with 500 status",
			statusCode:    http.StatusInternalServerError,
			expectNilData: true,
			expectError:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := testhelpers.NewMockArchivesVersionsServer(t, tc.statusCode)
			defer server.Close()
			app := &app{client: http.DefaultClient}
			data, err := app.getDownloadPageContents(context.Background(), server.URL)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if (tc.expectNilData && data != nil) || (!tc.expectNilData && data == nil) {
				t.Errorf("expect nil data is set to `%v` but data is nil %v", tc.expectNilData, data == nil)
			}

			if !tc.expectNilData && data != nil {
				if !testhelpers.IsDataEqualDownloadPageContents(t, data) {
					t.Error("response data does not match expected")
				}
			}
		})
	}
}

func TestGetScyllaVersions(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		expectNilData bool
		expectError   bool
	}{
		{
			name:          "success with 200 status",
			statusCode:    http.StatusOK,
			expectNilData: false,
			expectError:   false,
		},
		{
			name:          "failure with 404 status",
			statusCode:    http.StatusNotFound,
			expectNilData: true,
			expectError:   true,
		},
		{
			name:          "failure with 500 status",
			statusCode:    http.StatusInternalServerError,
			expectNilData: true,
			expectError:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := testhelpers.NewMockScyllaVersionsServer(t, tc.statusCode)
			defer server.Close()
			client := testhelpers.NewMockHTTPClientWithURL(t, server.URL, "", "")
			app := &app{client: client}

			data, err := app.getScyllaVersions(context.Background())
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if (tc.expectNilData && data != nil) || (!tc.expectNilData && data == nil) {
				t.Errorf("expect nil data is set to `%v` but data is nil %v", tc.expectNilData, data == nil)
			}

			if !tc.expectNilData && data != nil {
				if !testhelpers.IsDataEqualScyllaVersionsContents(t, data) {
					t.Error("response data does not match expected")
				}
			}
		})
	}
}

func TestParseDownloadedXMLContents(t *testing.T) {
	tests := []struct {
		name           string
		input          []byte
		expectError    bool
		expectedOutput []archiveMetadata
	}{
		{
			name:           "invalid xml content",
			input:          []byte("non xml data"),
			expectError:    true,
			expectedOutput: nil,
		},
		{
			name:        "valid xml content",
			input:       []byte(validXMLTestData),
			expectError: false,
			expectedOutput: []archiveMetadata{
				{
					version: "2025.1.0",
					link:    "https://s3.amazonaws.com/downloads.scylladb.com/downloads/scylla/relocatable/scylladb-2025.1/scylla-cqlsh-2025.1.0-0.20250325.9dca28d2b818",
				},
				{
					version: "2025.1.0~rc4",
					link:    "https://s3.amazonaws.com/downloads.scylladb.com/downloads/scylla/relocatable/scylladb-2025.1/scylla-cqlsh-2025.1.0~rc4-0.20250323.bc983017832c",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDownloadedXMLContents(tc.input)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(got, tc.expectedOutput) {
				t.Errorf("expect %v but got %v", tc.expectedOutput, got)
			}
		})
	}
}

func TestParseDownloadedJSONScyllaVersions(t *testing.T) {
	tests := []struct {
		name           string
		input          []byte
		expectError    bool
		expectedOutput map[string]string
	}{
		{
			name:           "invalid json content",
			input:          []byte("non json data"),
			expectError:    true,
			expectedOutput: nil,
		},
		{
			name:           "valid json content",
			input:          []byte(validJSONTestData),
			expectError:    false,
			expectedOutput: map[string]string{"2025.1.0": "DISABLED", "2025.2.1": "ENABLED"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDownloadedJSONScyllaVersions(tc.input)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(got, tc.expectedOutput) {
				t.Errorf("expect %v but got %v", tc.expectedOutput, got)
			}
		})
	}
}

const validXMLTestData = `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
    <Contents>
        <Key>downloads/scylla/relocatable/scylladb-2025.1/00-Build-2025.1.0-0.20250325.9dca28d2b818.txt</Key>
        <LastModified>2025-04-01T08:36:25.000Z</LastModified>
        <ETag>&quot;f3bf38909ad6ac3abd9ffe954a894589&quot;</ETag>
        <ChecksumAlgorithm>CRC64NVME</ChecksumAlgorithm>
        <ChecksumType>FULL_OBJECT</ChecksumType>
        <Size>1779</Size>
        <StorageClass>STANDARD</StorageClass>
    </Contents>
	<Contents>
        <Key>downloads/scylla/relocatable/scylladb-2025.1/scylla-cqlsh-2025.1.0-0.20250325.9dca28d2b818.aarch64.tar.gz</Key>
        <LastModified>2025-04-01T08:36:26.000Z</LastModified>
        <ETag>&quot;8a308a0db6ef53601da902e022cae94f&quot;</ETag>
        <ChecksumAlgorithm>CRC64NVME</ChecksumAlgorithm>
        <ChecksumType>FULL_OBJECT</ChecksumType>
        <Size>1172131</Size>
        <StorageClass>STANDARD</StorageClass>
    </Contents>
    <Contents>
        <Key>downloads/scylla/relocatable/scylladb-2025.1/scylla-cqlsh-2025.1.0-0.20250325.9dca28d2b818.x86_64.tar.gz</Key>
        <LastModified>2025-04-01T08:36:26.000Z</LastModified>
        <ETag>&quot;3768a5c96618aa0e630007cc9bd8f05a&quot;</ETag>
        <ChecksumAlgorithm>CRC64NVME</ChecksumAlgorithm>
        <ChecksumType>FULL_OBJECT</ChecksumType>
        <Size>1200917</Size>
        <StorageClass>STANDARD</StorageClass>
    </Contents>
	<Contents>
        <Key>downloads/scylla/relocatable/scylladb-2025.1/scylla-cqlsh-2025.1.0~rc4-0.20250323.bc983017832c.x86_64.tar.gz</Key>
        <LastModified>2025-03-25T07:08:03.000Z</LastModified>
        <ETag>&quot;eac6170afe40b2723ea42648e1620efa&quot;</ETag>
        <ChecksumAlgorithm>CRC64NVME</ChecksumAlgorithm>
        <ChecksumType>FULL_OBJECT</ChecksumType>
        <Size>1200950</Size>
        <StorageClass>STANDARD</StorageClass>
    </Contents>
</ListBucketResult>`

const validJSONTestData = `{
    "data": {
        "scyllaVersions": [
            {
                "id": 209,
                "version": "2025.1.0",
                "name": "Scylla Enterprise",
                "description": "Scylla Enterprise 2025.1.0",
                "newCluster": "DISABLED"
            },
			{
                "id": 229,
                "version": "2025.2.1",
                "name": "Scylla Enterprise",
                "description": "Scylla Enterprise 2025.2.1",
                "newCluster": "ENABLED"
            }
		]
    }
}`
