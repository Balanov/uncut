# OpenAI-compatible providers

UNCUT sends non-streaming Chat Completions requests to
`<base-url>/chat/completions`. Set the base URL to the API prefix, such as
`https://provider.example/v1`, not to the full completion route.

The model ID is passed through unchanged. Choose an ID available to your
account; protocol compatibility does not guarantee that every model supports
tools or every parameter UNCUT sends. UNCUT does not discover models, retry
failed requests, or implement a streaming transport.

## Request body

UNCUT omits `stream`. A gateway should return one Chat Completions response.

- `model` is the model ID you configured.
- `messages` contains the full conversation, including the system prompt and any tool results.
- `tools` describes the four functions the model can call and their argument schemas.
- `max_tokens` sets the output limit for each request. With `--max-tokens 0` (the default), UNCUT omits this field.

<details>
<summary>Request captured with <code>--model test-model --max-tokens 128 --no-agents "Say hello."</code></summary>

```json
{
  "model": "test-model",
  "messages": [
    {
      "role": "system",
      "content": "You are a coding agent working in a local workspace. Use the available tools to complete the user's request. Inspect before editing. Run relevant checks. Do not claim success without evidence. File tools are scoped to the workspace; shell commands run from its root."
    },
    {
      "role": "user",
      "content": "Say hello."
    }
  ],
  "tools": [
    {
      "type": "function",
      "function": {
        "name": "read_file",
        "description": "Read an entire UTF-8 text file. The result is never truncated.",
        "parameters": {
          "additionalProperties": false,
          "properties": {
            "path": {"description": "Workspace-relative path.", "type": "string"}
          },
          "required": ["path"],
          "type": "object"
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "write_file",
        "description": "Write the complete contents of a UTF-8 text file, creating parent directories.",
        "parameters": {
          "additionalProperties": false,
          "properties": {
            "content": {"type": "string"},
            "path": {"description": "Workspace-relative path.", "type": "string"}
          },
          "required": ["path", "content"],
          "type": "object"
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "replace",
        "description": "Replace exactly one occurrence of old with new in a UTF-8 text file.",
        "parameters": {
          "additionalProperties": false,
          "properties": {
            "new": {"type": "string"},
            "old": {"type": "string"},
            "path": {"description": "Workspace-relative path.", "type": "string"}
          },
          "required": ["path", "old", "new"],
          "type": "object"
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "run_command",
        "description": "Run a shell command in the workspace. Return the complete combined stdout/stderr and exit code without truncation.",
        "parameters": {
          "additionalProperties": false,
          "properties": {
            "command": {"type": "string"}
          },
          "required": ["command"],
          "type": "object"
        }
      }
    }
  ],
  "max_tokens": 128
}
```

</details>

[The local proof server](../bench/proof.py) checks the messages it receives,
including tool results and history from resumed sessions.

## Configure an endpoint

Keep credentials in the process environment, outside the repository and session
files. The CLI accepts `UNCUT_API_KEY` (falling back to `OPENAI_API_KEY`),
`UNCUT_BASE_URL` (falling back to `OPENAI_BASE_URL`), and `UNCUT_MODEL`.
`--base-url` and `--model` override their environment defaults.

For example, after setting `UNCUT_API_KEY` privately in your shell:

```sh
export UNCUT_BASE_URL='https://provider.example/v1'
export UNCUT_MODEL='your-model-id'
uncut --max-steps 1 --no-agents 'Reply with a short greeting; do not use tools.'
```

Windows PowerShell:

```powershell
$env:UNCUT_BASE_URL = 'https://provider.example/v1'
$env:UNCUT_MODEL = 'your-model-id'
uncut --max-steps 1 --no-agents 'Reply with a short greeting; do not use tools.'
```

These are configuration examples, not claims that a particular service has been
verified. Use a disposable workspace for manual checks: UNCUT shell tools run
without a sandbox. A live request can incur provider charges. Do not put real
keys in commands you share, Git commits, fixtures, logs, or bug reports.

## Failure behavior and local verification

- HTTP failures preserve their status code and response body in `ProviderError`,
  including non-JSON gateway errors. Inspect and redact diagnostics before sharing
  them; an upstream response body can contain sensitive information.
- Successful HTTP responses with invalid UTF-8, invalid JSON, or no choices are
  rejected explicitly. Invalid UTF-8 is not silently replaced with other text.
- Canceling a request during a response-body read returns a wrapped cancellation
  error and closes the body. UNCUT does not retry these requests automatically.

The provider tests use local `httptest` servers and synthetic credentials; they
need neither a hosted provider account nor internet access:

```sh
go test -count=1 ./internal/harness -run TestOpenAIProvider
```

A successful one-turn manual check establishes only that model's and request's
compatibility. Tool calls, tool-result continuation, truncation, and errors need
their own checks before making broader compatibility claims.
