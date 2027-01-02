package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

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

func TestInvalidAgentsFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected model request")
		http.Error(w, "unexpected request", http.StatusBadRequest)
	}))
	defer server.Close()

	var stdout, stderr bytes.Buffer
	code := run([]string{"-model", "test", "-base-url", server.URL, "-cwd", dir, "hello"}, emptyStdin(t), &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "AGENTS.md is not valid UTF-8") {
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

// TestReadmeFlagTable keeps the "Flags" table in README.md in step with the
// FlagSet: every flag has one row, and every default in the table is the one
// the FlagSet defines.
func TestReadmeFlagTable(t *testing.T) {
	for _, name := range []string{"UNCUT_MODEL", "UNCUT_BASE_URL", "OPENAI_BASE_URL"} {
		t.Setenv(name, "")
	}
	invocationDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"-help"}, emptyStdin(t), &stdout, &stderr); code != 0 {
		t.Fatalf("help exit code %d", code)
	}
	// PrintDefaults writes "  -name type" and then the usage, which ends in
	// "(default value)" unless the default is the zero value.
	defaults := map[string]string{}
	var current string
	for _, line := range strings.Split(stderr.String(), "\n") {
		if fields := strings.Fields(line); strings.HasPrefix(line, "  -") && len(fields) > 0 {
			current = strings.TrimPrefix(fields[0], "-")
			defaults[current] = ""
			line = strings.Join(fields[1:], " ")
		}
		if current == "" {
			continue
		}
		if i := strings.LastIndex(line, "(default "); i >= 0 {
			value := strings.TrimSuffix(line[i+len("(default "):], ")")
			if unquoted, err := strconv.Unquote(value); err == nil {
				value = unquoted
			}
			defaults[current] = value
		}
	}
	if len(defaults) == 0 {
		t.Fatalf("no flags in help output: %q", stderr.String())
	}

	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	section := string(readme)
	start := strings.Index(section, "### Flags")
	if start < 0 {
		t.Fatal("README.md has no Flags section")
	}
	section = section[start:]
	if end := strings.Index(section[len("### Flags"):], "\n#"); end >= 0 {
		section = section[:len("### Flags")+end]
	}
	rows := map[string]string{}
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(strings.Trim(line, "| "), "|")
		if len(cells) < 2 || !strings.HasPrefix(strings.TrimSpace(cells[0]), "`--") {
			continue
		}
		name := strings.Fields(strings.Trim(strings.TrimSpace(cells[0]), "`"))[0]
		name = strings.TrimPrefix(name, "--")
		if _, seen := rows[name]; seen {
			t.Errorf("README.md lists --%s twice", name)
		}
		rows[name] = strings.TrimSpace(cells[1])
	}

	for name, want := range defaults {
		cell, ok := rows[name]
		if !ok {
			t.Errorf("README.md Flags table has no row for --%s", name)
			continue
		}
		got, literal := strings.CutPrefix(cell, "`")
		got = strings.TrimSuffix(got, "`")
		switch {
		case cell == "current directory":
			if want != invocationDir {
				t.Errorf("--%s: README says the current directory, FlagSet default is %q", name, want)
			}
		case !literal:
			if want != "" {
				t.Errorf("--%s: README default %q, FlagSet default %q", name, cell, want)
			}
		case want == "":
			if got != "0" && got != "false" {
				t.Errorf("--%s: README default %q, FlagSet has no default", name, got)
			}
		default:
			wantDuration, errWant := time.ParseDuration(want)
			gotDuration, errGot := time.ParseDuration(got)
			if errWant == nil && errGot == nil {
				if wantDuration != gotDuration {
					t.Errorf("--%s: README default %s, FlagSet default %s", name, got, want)
				}
			} else if got != want {
				t.Errorf("--%s: README default %q, FlagSet default %q", name, got, want)
			}
		}
	}
	for name := range rows {
		if _, ok := defaults[name]; !ok {
			t.Errorf("README.md Flags table lists --%s, which the FlagSet does not define", name)
		}
	}
}

// Exercise the actual linker flag and compare a normal binary with its embedded
// build info, rather than relying on the version of the test executable.
func TestBuiltVersion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ldflags string
		want    string
	}{
		{name: "build info"},
		{name: "linker override", ldflags: "-X main.version=9.9.9", want: "9.9.9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binary := filepath.Join(t.TempDir(), "uncut.exe")
			args := []string{"build", "-o", binary}
			if tc.ldflags != "" {
				args = append(args, "-ldflags", tc.ldflags)
			}
			args = append(args, ".")
			if output, err := exec.Command("go", args...).CombinedOutput(); err != nil {
				t.Fatalf("go build: %v: %s", err, output)
			}
			want := tc.want
			if want == "" {
				info, err := buildinfo.ReadFile(binary)
				if err != nil {
					t.Fatal(err)
				}
				want = info.Main.Version
			}
			var stdout, stderr bytes.Buffer
			cmd := exec.Command(binary, "--version")
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil || stdout.String() != "uncut "+want+"\n" || stderr.Len() != 0 {
				t.Fatalf("--version: err=%v stdout=%q stderr=%q, want %q", err, stdout.String(), stderr.String(), "uncut "+want+"\n")
			}
		})
	}
}
