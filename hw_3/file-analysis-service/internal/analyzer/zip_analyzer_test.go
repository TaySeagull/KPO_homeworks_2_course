package analyzer

import (
	"archive/zip"
	"bytes"
	"testing"
)

func makeZIP(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create ZIP entry: %v", err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatalf("write ZIP entry: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close ZIP writer: %v", err)
	}
	return buffer.Bytes()
}

func TestZIPAnalyzerValidGoProject(t *testing.T) {
	data := makeZIP(t, map[string]string{
		"go.mod":  "module example.com/test\n\ngo 1.26.8\n",
		"main.go": "package main\nfunc main() {}\n",
	})

	successful, details := NewZIPAnalyzer().Analyze(data)
	if !successful {
		t.Fatalf("expected valid project, got: %s", details)
	}
}

func TestZIPAnalyzerRejectsInvalidZIP(t *testing.T) {
	successful, _ := NewZIPAnalyzer().Analyze([]byte("not a zip"))
	if successful {
		t.Fatal("expected invalid ZIP to be rejected")
	}
}

func TestZIPAnalyzerRequiresGoMod(t *testing.T) {
	data := makeZIP(t, map[string]string{"main.go": "package main\nfunc main() {}"})
	successful, _ := NewZIPAnalyzer().Analyze(data)
	if successful {
		t.Fatal("expected archive without go.mod to be rejected")
	}
}

func TestZIPAnalyzerRequiresMainFile(t *testing.T) {
	data := makeZIP(t, map[string]string{
		"go.mod": "module example.com/test",
		"app.go": "package app",
	})
	successful, _ := NewZIPAnalyzer().Analyze(data)
	if successful {
		t.Fatal("expected archive without main.go to be rejected")
	}
}

func TestZIPAnalyzerRejectsUnsafePath(t *testing.T) {
	data := makeZIP(t, map[string]string{
		"../outside.txt": "unsafe",
		"go.mod":         "module example.com/test",
		"main.go":        "package main\nfunc main() {}",
	})
	successful, _ := NewZIPAnalyzer().Analyze(data)
	if successful {
		t.Fatal("expected archive with unsafe path to be rejected")
	}
}
