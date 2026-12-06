package analyzer

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"
)

// Constants for ZIP archive analysis
const (
	MaxArchiveSize      = 50 << 20
	MaxUncompressedSize = 200 << 20
	MaxArchiveEntries   = 10000
)

// Structure for the ZIP analyzer
type ZIPAnalyzer struct{}

// Creates a new instance of ZIPAnalyzer
func NewZIPAnalyzer() *ZIPAnalyzer {
	return &ZIPAnalyzer{}
}

// Analyzes the provided ZIP archive data and returns whether it is valid along with a message
func (a *ZIPAnalyzer) Analyze(data []byte) (bool, string) {
	if len(data) == 0 {
		return false, "The uploaded archive is empty"
	}

	if len(data) > MaxArchiveSize {
		return false, "The archive exceeds the 50 MB limit"
	}

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, "The uploaded file is not a valid ZIP archive"
	}

	if len(reader.File) > MaxArchiveEntries {
		return false, "The archive contains too many files"
	}

	// flags
	hasGoMod := false
	hasGoFile := false
	hasMainFile := false
	var totalUncompressed uint64

	for _, file := range reader.File {
		name := strings.ReplaceAll(file.Name, "\\", "/")
		cleanName := path.Clean(name)

		if strings.HasPrefix(name, "/") || cleanName == ".." ||
			strings.HasPrefix(cleanName, "../") {
			return false, "The archive contains an unsafe file path"
		}

		if file.FileInfo().IsDir() {
			continue
		}

		totalUncompressed += file.UncompressedSize64
		if totalUncompressed > MaxUncompressedSize {
			return false, "The uncompressed archive exceeds the 200 MB limit"
		}

		if cleanName == "go.mod" || strings.HasSuffix(cleanName, "/go.mod") {
			hasGoMod = true
		}
		if strings.HasSuffix(cleanName, ".go") {
			hasGoFile = true
		}
		if path.Base(cleanName) == "main.go" {
			hasMainFile = true
		}

		// Read each entry
		entry, err := file.Open()
		if err != nil {
			return false, fmt.Sprintf("Cannot open archive entry %q", file.Name)
		}
		_, copyErr := io.Copy(io.Discard, entry)
		closeErr := entry.Close()
		if copyErr != nil || closeErr != nil {
			return false, fmt.Sprintf("Archive entry %q is corrupted", file.Name)
		}
	}

	if !hasGoMod {
		return false, "The archive does not contain a go.mod file"
	}

	if !hasGoFile {
		return false, "The archive does not contain any Go source files"
	}

	if !hasMainFile {
		return false, "The archive does not contain a main.go entry point"
	}

	return true, "The archive is a valid Go project: go.mod and Go source files were found"
}
