<div align="center">
  <img src="docs/readme/hero.png" alt="UNCUT — the lossless, headless coding agent harness. One static binary, four tools, zero silent context cuts." width="100%">
  <p><strong>Full context in. Complete results out. Explicit failure when the provider cuts.</strong></p>
  <p>Linux · macOS · Windows · amd64 + arm64 · MIT</p>
  <p>
    <a href="#install">Install</a> ·
    <a href="#quick-start">Quick start</a> ·
    <a href="#verify-the-lossless-contract">Lossless proof</a> ·
    <a href="BENCHMARKS.md">Measurements</a> ·
    <a href="https://balanov.pro/uncut/">Website</a> ·
    <a href="README_RU.md">Русский</a>
  </p>
  <p>
    <a href="https://github.com/Balanov/uncut/actions/workflows/ci.yml"><img src="https://github.com/Balanov/uncut/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
    <a href="https://github.com/Balanov/uncut/releases/latest"><img src="https://img.shields.io/github/v/release/Balanov/uncut" alt="Latest release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT license"></a>
    <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.26+"></a> <a href="https://github.com/Balanov/uncut"><img src="https://img.shields.io/github/stars/Balanov/uncut?style=social" alt="GitHub stars"></a>
  </p>
</div>

**The problem.** Coding agents silently cut the tool output you need: the provider truncates the context, the agent works with half a file, and the run still ends with exit code 0.

**What you get.**

- Four tools over plain stdin/stdout - read, write, run, and the agent loop itself.
- Full history on every model call - the context is never quietly trimmed.
- Explicit failure when a provider cuts a response - a truncated answer is an error, not a result.
- Append-only JSONL sessions - the whole run is replayable after the fact.
- One static Go binary, no runtime dependencies - the same behaviour in a container and on a laptop.
- Any OpenAI-compatible endpoint, local models included.


<div align="center">
  <img src="docs/readme/demo.gif" alt="UNCUT lossless proof: six recorded checks pass, including complete byte transport and explicit rejection of provider truncation" width="100%">
  <p><sub>Six recorded scenarios against a deterministic local provider. <a href="bench/results/windows-amd64-proof.json">Raw results</a> · <a href="bench/README.md">Run it yourself</a>. Transport checks, not a model-quality benchmark.</sub></p>
</div>

UNCUT is a tiny coding-agent harness for shell pipelines, CI jobs, containers, and agent experiments. It deliberately has no TUI, telemetry, plugin system, background agents, automatic retries, or context compaction.

The entire conversation is sent on every model call. File contents and combined command output are never truncated by UNCUT. If the provider cuts a response at its output limit, UNCUT exits with an error instead of presenting a partial answer as success. [Run the proof yourself](bench/README.md) or inspect the [recorded measurements](BENCHMARKS.md).

## Why UNCUT?

- **Lossless by default.** No summarization, pruning, sliding windows, or silent output caps.
- **Headless only.** Final text goes to stdout; structured NDJSON events are available with `--json`.
- **Small and portable.** One statically linked Go binary, no runtime or third-party Go dependencies.
- **Provider neutral.** Works with OpenAI-compatible Chat Completions endpoints, including local servers.
- **Resumable.** Optional append-only JSONL sessions preserve every message and tool result.
- **Forkable.** 837 lines of implementation Go, four tools, one provider protocol, one agent loop, MIT license.

<div align="center">
  <img src="docs/readme/proof.png" alt="The UNCUT agent loop and recorded proof: 442,400 bytes of file and prompt unchanged, 213,018 bytes of combined output unchanged, and exit 3 with zero partial stdout on provider truncation" width="100%">
  <p><sub>The lossless contract, with links to reproducible evidence in <a href="BENCHMARKS.md">BENCHMARKS.md</a>.</sub></p>
</div>

## Install

### Linux

```sh
VERSION=0.2.4
ARCH=amd64  # Use arm64 on ARM64.
curl -fSLo uncut "https://github.com/Balanov/uncut/releases/download/v${VERSION}/uncut-linux-${ARCH}"
mkdir -p "$HOME/.local/bin"
install -m 0755 uncut "$HOME/.local/bin/uncut"
export PATH="$HOME/.local/bin:$PATH"
uncut --version
```

Make sure `$HOME/.local/bin` is on your `PATH`.

### macOS

```sh
VERSION=0.2.4
ARCH=arm64  # Use amd64 on Intel.
curl -fSLo uncut "https://github.com/Balanov/uncut/releases/download/v${VERSION}/uncut-darwin-${ARCH}"
mkdir -p "$HOME/.local/bin"
install -m 0755 uncut "$HOME/.local/bin/uncut"
export PATH="$HOME/.local/bin:$PATH"
uncut --version
```

### Windows PowerShell

Choose the file for your processor. Use `uncut-windows-amd64.exe` on x64 or `uncut-windows-arm64.exe` on ARM64.

```powershell
$Version = "0.2.4"
$Asset = "uncut-windows-amd64.exe"  # On ARM64, set $Asset = "uncut-windows-arm64.exe"
$Release = "https://github.com/Balanov/uncut/releases/download/v$Version"
$Dest = "$env:LOCALAPPDATA\Programs\UNCUT"
New-Item -ItemType Directory -Force $Dest | Out-Null
Invoke-WebRequest -UseBasicParsing -Uri "$Release/$Asset" -OutFile "$Dest\$Asset"
Invoke-WebRequest -UseBasicParsing -Uri "$Release/checksums.txt" -OutFile "$Dest\checksums.txt"
$Hash = (Get-FileHash -Algorithm SHA256 -LiteralPath "$Dest\$Asset").Hash
if ((Get-Content -LiteralPath "$Dest\checksums.txt") -contains "$Hash  $Asset") {
    Move-Item -LiteralPath "$Dest\$Asset" -Destination "$Dest\uncut.exe" -Force
    $env:Path = "$Dest;$env:Path"
    uncut --version
} else {
    throw "Checksum mismatch for $Asset"
}
```

Add `$Dest` to your user `PATH` to make UNCUT available in future terminals.

### Checksums and OS warnings

Every release includes `checksums.txt`. For example, verify a Linux download with:

```sh
VERSION=0.2.4
ARCH=amd64
curl -fSLO "https://github.com/Balanov/uncut/releases/download/v${VERSION}/checksums.txt"
grep "uncut-linux-${ARCH}$" checksums.txt | sha256sum -c -
```

The binaries are not code-signed yet, so SmartScreen or Gatekeeper may warn. Verify the SHA-256 checksum before allowing a downloaded executable. On macOS, after verification, remove quarantine from this file only:

```sh
xattr -d com.apple.quarantine "$HOME/.local/bin/uncut"
```

You can also build from source instead.

### Go install and source builds

With Go 1.26+:

```sh
go install github.com/Balanov/uncut/cmd/uncut@latest
```

Or build a checkout:

```sh
git clone https://github.com/Balanov/uncut.git
cd uncut
go build -trimpath -ldflags="-s -w" -o bin/uncut ./cmd/uncut
```

On Windows, use `bin/uncut.exe` as the output path.

`uncut --version` reports the release version embedded at build time, or the Go
module version for other builds, which may be a VCS-derived version or `(devel)`.
For a custom build, pass `-ldflags="-X main.version=9.9.9"` to `go build`.

**Track it.** [Star the repository](https://github.com/Balanov/uncut) if the harness does its job · [Releases](https://github.com/Balanov/uncut/releases) · [Changelog](CHANGELOG.md) · [Website](https://balanov.pro/uncut/)

## Quick start

Set a model and API key:

```sh
export UNCUT_API_KEY="your-api-key"
export UNCUT_MODEL="your-model-id"
uncut "Inspect this repository and fix the failing tests"
```

For an OpenAI-compatible provider, also set its base URL:

```sh
export UNCUT_BASE_URL="https://your-provider.example/api/v1"
```

For a local Ollama server with an installed tool-capable model (this exact setup was smoke-tested with `qwen3:8b`):

```sh
ollama pull qwen3:8b
export UNCUT_BASE_URL="http://localhost:11434/v1"
export UNCUT_MODEL="qwen3:8b"
uncut "Explain this repository"
```

No API key is required by default for local endpoints. In PowerShell, set variables with `$env:UNCUT_BASE_URL = "..."` and `$env:UNCUT_MODEL = "..."`. Replace the example model with one actually installed on your machine; tool-call behavior depends on the model.

### Unix pipelines

```sh
git diff | uncut "Review this diff. Do not edit files."
cat failing-test.log | uncut "Find the likely cause"
```

Piped input is appended to the prompt verbatim. UNCUT accepts valid UTF-8 text and rejects invalid input rather than replacing bytes silently.

### JSONL events

```sh
uncut --json "Run the tests and fix the failure"
```

The event stream contains `user`, `assistant`, `assistant_meta`, `tool`, and finally `done` or `error` records. Assistant messages include complete tool calls; tool messages include complete results. Usage and finish reasons are separate `assistant_meta` events.

### Sessions

```sh
uncut --session .uncut/work.jsonl "Start the refactor"
uncut --session .uncut/work.jsonl "Continue with the tests"
```

If the file exists, UNCUT resumes its complete history. New messages are appended and synced after each step. A model step that UNCUT rejects — provider truncation, a tool call without an id or name, or an empty message — is not written to the session, so a failed run never leaves a session that the next run cannot resume. Invalid or partial records cause an explicit error; they are never discarded to make a session load.

Session files can contain source code, command output, and secrets. Store them accordingly and do not commit them accidentally.

## Configuration

| Environment variable | Purpose | Default |
| --- | --- | --- |
| `UNCUT_MODEL` | Model ID; required unless `--model` is used | none |
| `UNCUT_BASE_URL` | OpenAI-compatible base URL | `OPENAI_BASE_URL`, then `https://api.openai.com/v1` |
| `UNCUT_API_KEY` | Bearer token | `OPENAI_API_KEY`, then no token |

### Flags

| Flag | Default | Environment variable | Meaning |
| --- | --- | --- | --- |
| `--model <id>` | none | `UNCUT_MODEL` | Model ID; required |
| `--base-url <url>` | `https://api.openai.com/v1` | `UNCUT_BASE_URL`, then `OPENAI_BASE_URL` | OpenAI-compatible base URL |
| `--cwd <dir>` | current directory | — | Workspace for file tools and shell commands |
| `--session <file>` | none | — | Create or resume an append-only JSONL session |
| `--max-steps <n>` | `32` | — | Maximum model calls before exit code 4 |
| `--max-tokens <n>` | `0` | — | Explicit provider output limit; `0` uses the provider default |
| `--request-timeout <duration>` | `10m` | — | Per-request timeout; `0` disables it |
| `--json` | `false` | — | Emit NDJSON events instead of only final text |
| `--no-agents` | `false` | — | Do not read workspace `AGENTS.md` |
| `--version` | `false` | — | Print version and exit |

A flag overrides the environment variable in its row. The environment variable supplies the default when it is set.

`AGENTS.md` is read in full from the workspace root and added to the system prompt. On a resumed session, the original stored system message is reused.

## Tools

| Tool | Behavior |
| --- | --- |
| `read_file` | Reads an entire UTF-8 text file |
| `write_file` | Writes complete file contents and creates parent directories |
| `replace` | Replaces exactly one occurrence; zero or multiple matches fail |
| `run_command` | Returns the exit code and complete combined stdout/stderr |

File paths must stay inside the workspace. A path that reaches outside it through a symlink or a Windows junction is refused, not followed. `run_command` uses `/bin/sh -c` on Unix and `cmd.exe /D /S /C` on Windows.

Some Windows utilities can emit UTF-16 or code-page output rather than UTF-8. UNCUT rejects that output instead of guessing a conversion; configure commands to emit UTF-8 when possible.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Successful final answer |
| `1` | Provider, I/O, session, or execution error |
| `2` | Invalid command-line usage |
| `3` | Provider returned `finish_reason=length` or `max_tokens`; partial answer rejected |
| `4` | `--max-steps` reached before a final answer |

## What “lossless” means

UNCUT does not truncate, summarize, or rewrite valid UTF-8 prompts, stored messages, file contents, or command output. It does not extend a model's context window, and it cannot control provider-side processing. When the context or output limit is exceeded, the provider may reject or cut the response; UNCUT surfaces that failure instead of hiding it.

Binary files and invalid UTF-8 are rejected explicitly. UNCUT uses non-streaming Chat Completions and supports text plus tool calls, not images.

## Safety

**UNCUT is not a sandbox.** The model can execute shell commands with your operating-system user's permissions. Workspace checks on file tools do not constrain what a shell command can access. Run untrusted tasks in a disposable container or isolated environment, and review sessions and changes yourself.

There are no approval popups, automatic commits, automatic retries, or hidden recovery loops.

## Verify the lossless contract

The proof script drives the real binary against a deterministic local provider. It needs Python 3, but no API key, model, or third-party package:

```sh
go build -o bin/uncut ./cmd/uncut
python bench/proof.py ./bin/uncut
```

It checks complete large-file and command-output transport, exact session resume, edits, explicit truncation failures, step limits, and invalid UTF-8 handling. See the [recorded results](BENCHMARKS.md) and [reproduction commands](bench/README.md). These are transport tests, not model-quality benchmarks.

## Develop

```sh
gofmt -w cmd internal
go test -count=1 ./...
go vet ./...
```

The test suite includes complete large-file and large-command-output round trips, session resume, provider truncation, JSON output, and platform-specific shell behavior. See [CONTRIBUTING.md](CONTRIBUTING.md) for the project contract and PR checklist.

```text
cmd/uncut/          CLI and process exit codes
internal/harness/   agent loop, provider, tools, sessions, platform shells
bench/              lossless proof and benchmark drivers
assets/             logo and editable brand source
docs/               launch material
```

## Related projects

- [shim](https://github.com/Balanov/shim) — a local-first harness for any model, MCP servers and Agent Skills.
- [skein](https://github.com/Balanov/skein) — fail-closed swarm orchestration with epoch-fenced work.
- [equal](https://github.com/Balanov/equal) — turns real API traffic into a local sandbox and an OpenAPI spec.
- [latch](https://github.com/Balanov/latch) — one tiny HTTPS contract between any agent and any service.
- [mcp-attest](https://github.com/Balanov/mcp-attest) — an authorization conformance harness for MCP servers.
- [ghost-research](https://github.com/Balanov/ghost-research) - GHOST: a local source scanner that finds repeated work in Python and 17 more languages, with reproducible timing experiments.
- [setti](https://github.com/Balanov/setti) - Setti: a native Windows settings launcher with fuzzy search over 220 Windows Settings pages and 25 native toggles, one 3.4 MB executable.
- [chunk-fold](https://github.com/Balanov/chunk-fold) - chunk-fold: group JSONL logs for AI agents, fold repeated stack traces losslessly and find the one different failure in 100 logs.
- [machine-labor-atlas](https://github.com/Balanov/machine-labor-atlas) - machine-labor-atlas: where AI-assisted code goes - 131 links to 33 open-source projects, with the data to reuse.
- [one-byte-apart](https://github.com/Balanov/one-byte-apart) - one-byte-apart: a crash test for coding agents: catch missing tool output even when the benchmark score stays the same.


## Related

- [pact](https://github.com/Balanov/pact) — a tiny contract for agent-initiated payments: quote, consent, commit, receipt, chained by digests.
- [attest](https://github.com/Balanov/attest) — offline verifier for PACT trails: one static Go binary, standard library only.

- [pact-conformance](https://github.com/Balanov/pact-conformance) — a GitHub Action that verifies a payment trail in CI and ships a badge.
- [awesome-pact](https://github.com/Balanov/awesome-pact) — implementations, merchants, adapters and writing about verifiable agent payments. Add yours in one line.
- [how to connect, install and run an agent locally](https://balanov.pro/ai-agent-setup/) - practical page on balanov.pro (in Russian)

## License

MIT. Fork it, modify it, ship it. See [LICENSE](LICENSE).
