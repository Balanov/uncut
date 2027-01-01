package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionRoundTripLargeMessages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	session, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	large := strings.Repeat("complete history — без потерь\n", 20000)
	want := []Message{
		{Role: "system", Content: "system"},
		{Role: "user", Content: large},
		{Role: "assistant", Content: "working", ToolCalls: []ToolCall{{ID: "call-1", Type: "function", Function: FunctionCall{Name: "read_file", Arguments: `{"path":"large.txt"}`}}}},
		{Role: "tool", ToolCallID: "call-1", Name: "read_file", Content: large},
	}
	for _, message := range want {
		if err := session.Append(message); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}

	resumed, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	got := resumed.Messages()
	if len(got) != len(want) {
		t.Fatalf("got %d messages, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Role != want[i].Role || got[i].Content != want[i].Content || got[i].ToolCallID != want[i].ToolCallID {
			t.Fatalf("message %d changed during round trip", i)
		}
		if len(got[i].ToolCalls) != len(want[i].ToolCalls) {
			t.Fatalf("message %d lost tool calls", i)
		}
	}
}

func TestSessionRefusesPartialRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.jsonl")
	if err := os.WriteFile(path, []byte(`{"v":1,"message":{"role":"user"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSession(path); err == nil {
		t.Fatal("expected invalid session to fail instead of dropping its last record")
	}
}

func TestSessionRefusesInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid-utf8.jsonl")
	record := append([]byte(`{"v":1,"message":{"role":"user","content":"`), 0xff)
	record = append(record, []byte(`"}}`+"\n")...)
	if err := os.WriteFile(path, record, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSession(path); err == nil {
		t.Fatal("expected invalid UTF-8 to fail instead of replacing bytes")
	}
}

func TestOpenSession_missingFinalNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	original := `{"v":1,"message":{"role":"user","content":"first"}}`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	session, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(Message{Role: "assistant", Content: "second"}); err != nil {
		t.Fatal(err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}

	resumed, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	messages := resumed.Messages()
	if len(messages) != 2 || messages[0].Content != "first" || messages[1].Content != "second" {
		t.Fatalf("unexpected messages after resume: %+v", messages)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(contents), original+"\n") {
		t.Fatalf("original record changed: %s", contents)
	}
}

// An interrupted run can cut the last record short. Opening that file must name
// the broken line, and the complete records before it must stay in the file so
// that they can still be read.
func TestOpenSession_truncatedLastRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	session, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, message := range []Message{
		{Role: "user", Content: "first"},
		{Role: "assistant", Content: "second"},
	} {
		if err := session.Append(message); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	complete, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	truncated := string(complete) + `{"v":1,"message":{"role":"user","content":"thi`
	if err := os.WriteFile(path, []byte(truncated), 0o600); err != nil {
		t.Fatal(err)
	}

	broken, err := OpenSession(path)
	if err == nil {
		broken.Close()
		t.Fatalf("a truncated last record was accepted; got messages %+v", broken.Messages())
	}
	if !strings.Contains(err.Error(), "record 3 ") {
		t.Fatalf("error does not name line 3: %v", err)
	}

	// The refusal must not touch the file: neither the broken line nor the
	// records before it may disappear.
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != truncated {
		t.Fatalf("the refused session file changed: %q", contents)
	}

	// Without the broken line, the earlier records load again.
	recovered := contents[:strings.LastIndexByte(string(contents), '\n')+1]
	if err := os.WriteFile(path, recovered, 0o600); err != nil {
		t.Fatal(err)
	}
	resumed, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	messages := resumed.Messages()
	if len(messages) != 2 || messages[0].Content != "first" || messages[1].Content != "second" {
		t.Fatalf("records before the broken line were lost: %+v", messages)
	}
}
