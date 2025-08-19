// Package testhelpers provides custom types and useful routines to construct tests and perform assertions.
package testhelpers

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func IsDataEqualDownloadPageContents(t *testing.T, data []byte) bool {
	t.Helper()
	srcData, err := loadArchivesVersionsContents("../testdata/archives-versions.2025.2.xml")
	if err == nil && bytes.Equal(data, srcData) {
		return true
	}
	return false
}

func IsDataEqualScyllaVersionsContents(t *testing.T, data []byte) bool {
	t.Helper()
	srcData, err := loadScyllaVersionsContents()
	if err != nil {
		return false
	}
	return reflect.DeepEqual(srcData, data)
}

func loadArchivesVersionsContents(testDataPath string) ([]byte, error) {
	return os.ReadFile(testDataPath)
}

func loadScyllaVersionsContents() ([]byte, error) {
	return os.ReadFile("../testdata/scylla-versions.json")
}
