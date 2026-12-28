package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Balanov/uncut/internal/harness"
)

func emptyStdin(t *testing.T) *os.File {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close() })
	return reader
}

func TestRunPlainOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(harness.CompletionResponse{Choices: []harness.Choice{{Message: harness.Message{Role: "assistant", Content: "ok"}, FinishReason: "stop"}}})
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	code := run([]string{"-model", "test", "-base-url", server.URL, "-cwd", t.TempDir(), "-no-agents", "hello"}, emptyStdin(t), &stdout, &stderr)
	if code != 0 || stdout.String() != "ok\n" || stderr.String() != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestRunJSONEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(harness.CompletionResponse{Choices: []harness.Choice{{Message: harness.Message{Role: "assistant", Content: "ok"}, FinishReason: "stop"}}})
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	code := run([]string{"-model", "test", "-base-url", server.URL, "-cwd", t.TempDir(), "-no-agents", "-json", "hello"}, emptyStdin(t), &stdout, &stderr)
	if code != 0 || stderr.String() != "" {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	decoder := json.NewDecoder(&stdout)
	var events []harness.Event
	for decoder.More() {
		var event harness.Event
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
	if len(events) != 4 || events[0].Type != "user" || events[1].Type != "assistant" || events[2].Type != "assistant_meta" || events[3].Type != "done" {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestRunTruncatedExitCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(harness.CompletionResponse{Choices: []harness.Choice{{Message: harness.Message{Role: "assistant", Content: "partial"}, FinishReason: "length"}}})
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	code := run([]string{"-model", "test", "-base-url", server.URL, "-cwd", t.TempDir(), "-no-agents", "hello"}, emptyStdin(t), &stdout, &stderr)
	if code != 3 || !strings.Contains(stderr.String(), "truncated") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}

func TestHelpExitsSuccessfully(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-help"}, emptyStdin(t), &stdout, &stderr); code != 0 {
		t.Fatalf("help exit code %d", code)
	}
}

func TestREADMEExitCodes(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(strings.ReplaceAll(string(readme), "\r\n", "\n"), "\n## Exit codes\n")
	if !ok {
		t.Fatal("README.md is missing the Exit codes section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	// run returns literals, passes codes to fail, or sets code after a runner error.
	pattern := regexp.MustCompile(`(?m)^\s*(?:return (?:fail\(.*?, )?|code :?= )([0-9]+)\b`)
	codes := pattern.FindAllSubmatch(source, -1)
	if len(codes) == 0 {
		t.Fatal("no exit codes found in main.go")
	}
	for _, match := range codes {
		row := "| `" + string(match[1]) + "` |"
		_, text, found := strings.Cut(section, "\n"+row)
		line, _, _ := strings.Cut(text, "\n")
		if !found || strings.Count(line, "|") != 3 {
			t.Fatalf("README.md must describe the trigger, stdout and stderr for exit code %s", match[1])
		}
	}
}
