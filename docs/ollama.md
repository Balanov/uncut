# Local models with Ollama

This page runs one UNCUT step against a model on your own machine. You need
[Ollama](https://ollama.com/) running and `uncut` on your `PATH`.

## 1. Pull a model

```sh
ollama pull qwen3:8b
```

Choose a model that supports tools. A model without tool support cannot use
UNCUT's four tools (`read_file`, `write_file`, `replace` and `run_command`), so it
cannot read files, edit them or run commands.

## 2. Set the variables

Linux and macOS:

```sh
export UNCUT_BASE_URL="http://localhost:11434/v1"
export UNCUT_MODEL="qwen3:8b"
export UNCUT_API_KEY="ollama"
```

Windows PowerShell:

```powershell
$env:UNCUT_BASE_URL = "http://localhost:11434/v1"
$env:UNCUT_MODEL = "qwen3:8b"
$env:UNCUT_API_KEY = "ollama"
```

- The base URL ends in `/v1`. UNCUT adds `/chat/completions` to it.
- The model ID is the name that `ollama list` shows, including the tag.
- A local Ollama server ignores the API key. Set a placeholder anyway if you have
  `OPENAI_API_KEY` in your shell: without `UNCUT_API_KEY`, UNCUT sends that key.

## 3. Run a single step

The command is the same in every shell:

```sh
uncut --max-steps 1 --no-agents "Reply with a short greeting; do not use tools."
```

This checks the connection and the model ID, not tool calls. To check those, use a
disposable folder, because UNCUT shell commands run without a sandbox:

```sh
uncut --max-steps 4 "List the files in this folder."
```

## Context length

By default, Ollama gives a model 4k tokens of context on a machine with less than
24 GiB of VRAM. That is small for a coding agent: Ollama recommends at least 64,000
tokens for coding tools, which needs more memory. UNCUT cannot change this setting.
Set it when you start the server:

```sh
OLLAMA_CONTEXT_LENGTH=64000 ollama serve
```

`ollama ps` shows the value in use. See Ollama's
[context length page](https://docs.ollama.com/context-length) for other ways to set it.

## Slow answers

UNCUT sends a non-streaming Chat Completions request, so nothing appears until the
whole answer is ready. Each request can take up to 10 minutes. For a slower machine,
raise the limit:

```sh
uncut --request-timeout 30m "Explain this repository"
```

See [OpenAI-compatible providers](providers.md) for how UNCUT handles failures.
