package app

import (
	"bytes"
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/jeamon/cqlshutil/testhelpers"
)

func TestListAllArchiveVersions(t *testing.T) {
	cases := []struct {
		name           string
		statusCode     int
		outputMedia    *bytes.Buffer
		expectError    bool
		expectedOutput []byte
	}{
		{
			name:           "success",
			statusCode:     http.StatusOK,
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte(expectedOutputOfListAll),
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
			archiveVersionsServer := testhelpers.NewMockArchivesVersionsServer(t, tc.statusCode)
			defer archiveVersionsServer.Close()
			scyllaVersionsServer := testhelpers.NewMockScyllaVersionsServer(t, tc.statusCode)
			defer scyllaVersionsServer.Close()
			client := testhelpers.NewMockHTTPClientWithURL(t, scyllaVersionsServer.URL, archiveVersionsServer.URL, "")
			app := New(client)
			err := app.ListAllArchiveVersions(context.Background(), tc.outputMedia)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(tc.outputMedia.Bytes(), tc.expectedOutput) {
				t.Errorf("expect %v but got %v", string(tc.expectedOutput), tc.outputMedia.String())
			}
		})
	}
}

func TestListArchiveVersionsGreaterThan(t *testing.T) {
	cases := []struct {
		name           string
		statusCode     int
		greaterThan    string
		outputMedia    *bytes.Buffer
		expectError    bool
		expectedOutput []byte
	}{
		{
			name:           "success",
			statusCode:     http.StatusOK,
			greaterThan:    "2025.1.4",
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte(expectedOutputOfListGreaterThan),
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
			archiveVersionsServer := testhelpers.NewMockArchivesVersionsServer(t, tc.statusCode)
			defer archiveVersionsServer.Close()
			scyllaVersionsServer := testhelpers.NewMockScyllaVersionsServer(t, tc.statusCode)
			defer scyllaVersionsServer.Close()
			client := testhelpers.NewMockHTTPClientWithURL(t, scyllaVersionsServer.URL, archiveVersionsServer.URL, "")
			app := New(client)
			/*f, err := os.Create("../testdata/list-greater.txt")
			if err != nil {
				t.Error("failed to open file")
			}
			defer f.Close()*/
			err := app.ListArchiveVersionsGreaterThan(context.Background(), tc.outputMedia, tc.greaterThan)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(tc.outputMedia.Bytes(), tc.expectedOutput) {
				t.Errorf("expect %v but got %v", string(tc.expectedOutput), tc.outputMedia.String())
			}
		})
	}
}

func TestListArchiveVersionsLesserThan(t *testing.T) {
	cases := []struct {
		name           string
		statusCode     int
		lessThan       string
		outputMedia    *bytes.Buffer
		expectError    bool
		expectedOutput []byte
	}{
		{
			name:           "success",
			statusCode:     http.StatusOK,
			lessThan:       "2025.1.4",
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte(expectedOutputOfListLessThan),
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
			archiveVersionsServer := testhelpers.NewMockArchivesVersionsServer(t, tc.statusCode)
			defer archiveVersionsServer.Close()
			scyllaVersionsServer := testhelpers.NewMockScyllaVersionsServer(t, tc.statusCode)
			defer scyllaVersionsServer.Close()
			client := testhelpers.NewMockHTTPClientWithURL(t, scyllaVersionsServer.URL, archiveVersionsServer.URL, "")
			app := New(client)
			err := app.ListArchiveVersionsLessThan(context.Background(), tc.outputMedia, tc.lessThan)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(tc.outputMedia.Bytes(), tc.expectedOutput) {
				t.Errorf("expect %v but got %v", string(tc.expectedOutput), tc.outputMedia.String())
			}
		})
	}
}

func TestListArchiveVersionsFromRange(t *testing.T) {
	cases := []struct {
		name           string
		statusCode     int
		lessThan       string
		greaterThan    string
		outputMedia    *bytes.Buffer
		expectError    bool
		expectedOutput []byte
	}{
		{
			name:           "success",
			statusCode:     http.StatusOK,
			lessThan:       "2025.2.0~rc0",
			greaterThan:    "2025.1.0~rc4",
			outputMedia:    &bytes.Buffer{},
			expectError:    false,
			expectedOutput: []byte(expectedOutputOfListRange),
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
			archiveVersionsServer := testhelpers.NewMockArchivesVersionsServer(t, tc.statusCode)
			defer archiveVersionsServer.Close()
			scyllaVersionsServer := testhelpers.NewMockScyllaVersionsServer(t, tc.statusCode)
			defer scyllaVersionsServer.Close()
			client := testhelpers.NewMockHTTPClientWithURL(t, scyllaVersionsServer.URL, archiveVersionsServer.URL, "")
			app := New(client)
			err := app.ListArchiveVersionsFromRange(context.Background(), tc.outputMedia, tc.greaterThan, tc.lessThan)
			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !reflect.DeepEqual(tc.outputMedia.Bytes(), tc.expectedOutput) {
				t.Errorf("expect %v but got %v", string(tc.expectedOutput), tc.outputMedia.String())
			}
		})
	}
}

const expectedOutputOfListAll = `VERSION		CLOUD
2025.1.0	DISABLED
2025.1.0~rc3	N/A
2025.1.0~rc4	N/A
2025.1.1	DISABLED
2025.1.3	N/A
2025.1.4	N/A
2025.1.5	DISABLED
2025.2.0	DISABLED
2025.2.0~rc0	N/A
2025.2.0~rc1	N/A
2025.2.1	ENABLED
`
const expectedOutputOfListGreaterThan = `VERSION		CLOUD
2025.1.5	DISABLED
2025.2.0	DISABLED
2025.2.0~rc0	N/A
2025.2.0~rc1	N/A
2025.2.1	ENABLED
`
const expectedOutputOfListLessThan = `VERSION		CLOUD
2025.1.0	DISABLED
2025.1.0~rc3	N/A
2025.1.0~rc4	N/A
2025.1.1	DISABLED
2025.1.3	N/A
`
const expectedOutputOfListRange = `VERSION		CLOUD
2025.1.1	DISABLED
2025.1.3	N/A
2025.1.4	N/A
2025.1.5	DISABLED
2025.2.0	DISABLED
`
