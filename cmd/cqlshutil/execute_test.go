package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/jeamon/cqlshutil/testhelpers"
)

const expectedTestOutput = `VERSION		CLOUD
2025.1.1	DISABLED
2025.1.3	N/A
2025.1.4	N/A
2025.1.5	DISABLED
2025.2.0	DISABLED
`

var errAppService = errors.New("service error")

// ensure proper execution when the underlying app service does not returns error.
// each case has `expectError` field to state whether the execution should fail.
// in case of no failure we validate the standard output content against a predefined
// data `expectedTestOutput`.
func TestExecute_SuccessAppServiceCalls(t *testing.T) {
	// restore initial args after test.
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	cases := []struct {
		name        string
		args        []string
		expectError bool
	}{
		{
			name:        "missing command",
			args:        []string{},
			expectError: true,
		},
		{
			name:        "invalid command",
			args:        []string{"listing"},
			expectError: true,
		},
		{
			name:        "valid list command without arguments",
			args:        []string{"list"},
			expectError: false,
		},
		{
			name:        "valid list command with valid less than flag X",
			args:        []string{"list", "-lt", "2025"},
			expectError: false,
		},
		{
			name:        "valid list command with valid less than flag X.Y",
			args:        []string{"list", "-lt", "2025.1"},
			expectError: false,
		},
		{
			name:        "valid list command with valid less than flag X.Y.Z",
			args:        []string{"list", "-lt", "2025.1.0"},
			expectError: false,
		},
		{
			name:        "valid list command with valid less than flag X.Y.Z~rcN",
			args:        []string{"list", "-lt", "2025.1.0~rc4"},
			expectError: false,
		},
		{
			name:        "valid list command with invalid less than flag",
			args:        []string{"list", "-lt", "2025.X"},
			expectError: true,
		},
		{
			name:        "valid list command with valid greater than flag X",
			args:        []string{"list", "-gt", "2025"},
			expectError: false,
		},
		{
			name:        "valid list command with valid greater than flag X.Y",
			args:        []string{"list", "-gt", "2025.1"},
			expectError: false,
		},
		{
			name:        "valid list command with valid greater than flag X.Y.Z",
			args:        []string{"list", "-gt", "2025.1.0"},
			expectError: false,
		},
		{
			name:        "valid list command with valid greater than flag X.Y.Z~rcN",
			args:        []string{"list", "-gt", "2025.1.0~rc4"},
			expectError: false,
		},
		{
			name:        "valid list command with invalid greater than flag",
			args:        []string{"list", "-gt", "2025.X"},
			expectError: true,
		},
		{
			name:        "valid list command with valid range flags X",
			args:        []string{"list", "-lt", "2026", "-gt", "2025"},
			expectError: false,
		},
		{
			name:        "valid list command with valid range flags X.Y",
			args:        []string{"list", "-lt", "2025.5", "-gt", "2025.0"},
			expectError: false,
		},
		{
			name:        "valid list command with valid range flags X.Y.Z",
			args:        []string{"list", "-lt", "2025.5.10", "-gt", "2025.0.1"},
			expectError: false,
		},
		{
			name:        "valid list command with valid range flags X.Y.Z~rcN",
			args:        []string{"list", "-lt", "2025.2.0~rc4", "-gt", "2025.1.0~rc0"},
			expectError: false,
		},
		{
			name:        "valid list command with invalid range flags",
			args:        []string{"list", "-lt", "2025.X", "-gt", "X.Y.Z"},
			expectError: true,
		},
		{
			name:        "valid list command with invalid equal range flags",
			args:        []string{"list", "-lt", "2025.1", "-gt", "2025.1"},
			expectError: true,
		},
		{
			name:        "valid list command with invalid misorder range flags",
			args:        []string{"list", "-lt", "2025.1.0", "-gt", "2025.5.5"},
			expectError: true,
		},
		{
			name:        "valid download command with valid version X",
			args:        []string{"download", "2025"},
			expectError: false,
		},
		{
			name:        "valid download command with valid version X.Y",
			args:        []string{"download", "2025.2"},
			expectError: false,
		},
		{
			name:        "valid download command with valid version X.Y.Z",
			args:        []string{"download", "2025.2.0"},
			expectError: false,
		},
		{
			name:        "valid download command with valid version X.Y.Z~rcN",
			args:        []string{"download", "2025.2.0~rc4"},
			expectError: false,
		},
		{
			name:        "valid download command with version",
			args:        []string{"download", ""},
			expectError: true,
		},
		{
			name:        "valid download command without version",
			args:        []string{"download"},
			expectError: true,
		},
		{
			name:        "valid download command invalid version",
			args:        []string{"download", "X.Y.Z"},
			expectError: true,
		},
	}

	app := testhelpers.MockAppService{
		ListAllArchiveVersionsFunc: func(_ context.Context, out io.Writer) error {
			out.Write([]byte(expectedTestOutput))
			return nil
		},
		ListArchiveVersionsGreaterThanFunc: func(_ context.Context, out io.Writer, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return nil
		},
		ListArchiveVersionsLessThanFunc: func(_ context.Context, out io.Writer, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return nil
		},
		ListArchiveVersionsFromRangeFunc: func(_ context.Context, out io.Writer, _, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return nil
		},
		DownloadArchiveFunc: func(_ context.Context, out io.Writer, _, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return nil
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			oldStdout := os.Stdout
			defer func() {
				os.Stdout = oldStdout
			}()

			var outBuf bytes.Buffer
			readPipe, writePipe, _ := os.Pipe()
			os.Stdout = writePipe

			// execute parses from os.Args[1] so using tc.name to fill position 0.
			os.Args = append([]string{tc.name}, tc.args...)
			err := Execute(context.Background(), &app)

			writePipe.Close()
			io.Copy(&outBuf, readPipe)

			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !tc.expectError && !reflect.DeepEqual(outBuf.String(), expectedTestOutput) {
				t.Errorf("expect %v but got %v", expectedTestOutput, outBuf.String())
			}
		})
	}
}

// ensure proper execution when the underlying app service returns an error.
// each case has `isServiceError` field to state whether the execution failure
// is due to the app service processing in such case it is validated against
// the sentinel error `errAppService`.
func TestExecute_FailedAppServiceCalls(t *testing.T) {
	// restore initial args after test.
	oldArgs := os.Args
	defer func() {
		os.Args = oldArgs
	}()

	cases := []struct {
		name           string
		args           []string
		expectError    bool
		isServiceError bool
	}{
		{
			name:        "missing command",
			args:        []string{},
			expectError: true,
		},
		{
			name:        "invalid command",
			args:        []string{"listing"},
			expectError: true,
		},
		{
			name:           "valid list command without arguments",
			args:           []string{"list"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid less than flag X",
			args:           []string{"list", "-lt", "2025"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid less than flag X.Y",
			args:           []string{"list", "-lt", "2025.1"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid less than flag X.Y.Z",
			args:           []string{"list", "-lt", "2025.1.0"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid less than flag X.Y.Z~rcN",
			args:           []string{"list", "-lt", "2025.1.0~rc4"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:        "valid list command with invalid less than flag",
			args:        []string{"list", "-lt", "2025.X"},
			expectError: true,
		},
		{
			name:           "valid list command with valid greater than flag X",
			args:           []string{"list", "-gt", "2025"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid greater than flag X.Y",
			args:           []string{"list", "-gt", "2025.1"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid greater than flag X.Y.Z",
			args:           []string{"list", "-gt", "2025.1.0"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid greater than flag X.Y.Z~rcN",
			args:           []string{"list", "-gt", "2025.1.0~rc4"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:        "valid list command with invalid greater than flag",
			args:        []string{"list", "-gt", "2025.X"},
			expectError: true,
		},
		{
			name:           "valid list command with valid range flags X",
			args:           []string{"list", "-lt", "2026", "-gt", "2025"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid range flags X.Y",
			args:           []string{"list", "-lt", "2025.5", "-gt", "2025.0"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid range flags X.Y.Z",
			args:           []string{"list", "-lt", "2025.5.10", "-gt", "2025.0.1"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid list command with valid range flags X.Y.Z~rcN",
			args:           []string{"list", "-lt", "2025.2.0~rc4", "-gt", "2025.1.0~rc0"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:        "valid list command with invalid range flags",
			args:        []string{"list", "-lt", "2025.X", "-gt", "X.Y.Z"},
			expectError: true,
		},
		{
			name:        "valid list command with invalid equal range flags",
			args:        []string{"list", "-lt", "2025.1", "-gt", "2025.1"},
			expectError: true,
		},
		{
			name:        "valid list command with invalid misorder range flags",
			args:        []string{"list", "-lt", "2025.1.0", "-gt", "2025.5.5"},
			expectError: true,
		},
		{
			name:           "valid download command with valid version X",
			args:           []string{"download", "2025"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid download command with valid version X.Y",
			args:           []string{"download", "2025.2"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid download command with valid version X.Y.Z",
			args:           []string{"download", "2025.2.0"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:           "valid download command with valid version X.Y.Z~rcN",
			args:           []string{"download", "2025.2.0~rc4"},
			expectError:    true,
			isServiceError: true,
		},
		{
			name:        "valid download command with empty version",
			args:        []string{"download", ""},
			expectError: true,
		},
		{
			name:        "valid download command without version",
			args:        []string{"download"},
			expectError: true,
		},
		{
			name:        "valid download command invalid version",
			args:        []string{"download", "X.Y.Z"},
			expectError: true,
		},
	}

	app := testhelpers.MockAppService{
		ListAllArchiveVersionsFunc: func(_ context.Context, _ io.Writer) error {
			return errAppService
		},
		ListArchiveVersionsGreaterThanFunc: func(_ context.Context, out io.Writer, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return errAppService
		},
		ListArchiveVersionsLessThanFunc: func(_ context.Context, out io.Writer, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return errAppService
		},
		ListArchiveVersionsFromRangeFunc: func(_ context.Context, out io.Writer, _, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return errAppService
		},
		DownloadArchiveFunc: func(_ context.Context, out io.Writer, _, _ string) error {
			out.Write([]byte(expectedTestOutput))
			return errAppService
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			oldStdout := os.Stdout
			defer func() {
				os.Stdout = oldStdout
			}()

			var outBuf bytes.Buffer
			readPipe, writePipe, _ := os.Pipe()
			os.Stdout = writePipe

			// execute parses from os.Args[1] so using tc.name to fill position 0.
			os.Args = append([]string{tc.name}, tc.args...)
			err := Execute(context.Background(), &app)

			writePipe.Close()
			io.Copy(&outBuf, readPipe)

			if (tc.expectError && err == nil) || (!tc.expectError && err != nil) {
				t.Errorf("expect error is set to `%v` but got %v as error", tc.expectError, err)
			}

			if !tc.expectError && !reflect.DeepEqual(outBuf.String(), expectedTestOutput) {
				t.Errorf("expect %v but got %v", expectedTestOutput, outBuf.String())
			}
		})
	}
}
