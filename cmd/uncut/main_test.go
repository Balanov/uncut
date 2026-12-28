package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestReadmeSessionExample(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(readme), "### Sessions")
	if !ok {
		t.Fatal("missing Sessions section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	_, block, found := strings.Cut(section, "```jsonl\n")
	records, _, closed := strings.Cut(block, "\n```")
	if !found || !closed {
		t.Fatal("missing JSONL example in Sessions")
	}

	// Read the example through the same decoder used by --session.
	path := filepath.Join(t.TempDir(), "work.jsonl")
	if err := os.WriteFile(path, []byte(records+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	session, err := harness.OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	messages := session.Messages()
	want := []string{"user", "assistant", "tool", "assistant"}
	if len(messages) != len(want) {
		t.Fatalf("got %d records, want %d", len(messages), len(want))
	}
	for i, msg := range messages {
		if msg.Role != want[i] {
			t.Errorf("record %d: got role %q, want %q", i+1, msg.Role, want[i])
		}
	}
	calls := messages[1].ToolCalls
	result := messages[2]
	if len(calls) != 1 || result.ToolCallID == "" || result.ToolCallID != calls[0].ID || result.Name != calls[0].Function.Name {
		t.Fatal("tool result does not match the assistant's call")
	}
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
