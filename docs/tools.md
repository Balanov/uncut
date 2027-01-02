# Tools

UNCUT offers the model four tools and no others. This page describes what each
tool takes, what it returns, and how it fails. The definitions sent to the
provider come from `ToolDefinitions()` in
[`internal/harness/tools.go`](../internal/harness/tools.go), and a test compares
this page with them.

Every argument is a string and every argument is required. The workspace is the
directory given with `--cwd`, or the current directory.

A failing tool does not stop the run. The model receives `error: ` followed by
the message as the tool result and can react to it. Arguments that are not
valid JSON and unknown tool names are reported the same way.

The three file tools share these rules:

- `path` is relative to the workspace. An absolute path works only if it points
  inside the workspace.
- A path that leaves the workspace is refused, also when it leaves through a
  symbolic link or a Windows junction.
- Only UTF-8 text is supported. Other content is refused, not converted.

## `read_file`

Reads an entire text file.

| Argument | Meaning |
| --- | --- |
| `path` | File to read |

**Returns** the complete content of the file. It is never truncated.

**Fails** when the file does not exist or cannot be read, when `path` is a
directory, and when the content is not valid UTF-8.

## `write_file`

Writes a complete text file. An existing file is overwritten.

| Argument | Meaning |
| --- | --- |
| `path` | File to write; missing parent directories are created |
| `content` | Complete new content; an empty string writes an empty file |

**Returns** `wrote N bytes to PATH`.

**Fails** when `content` is missing or `null`, and when the directory or the
file cannot be written. A missing `content` leaves an existing file unchanged.

## `replace`

Replaces one piece of text in an existing file.

| Argument | Meaning |
| --- | --- |
| `path` | File to change |
| `old` | Text to find; it must occur exactly once |
| `new` | Text to put in its place; an empty string deletes `old` |

**Returns** `replaced N bytes with M bytes in PATH`, where the numbers are the
sizes of `old` and `new`.

**Fails** when `old` is empty, when `old` occurs zero times or more than once
(the error gives the count), when `new` is missing or `null`, and when the file
cannot be read or written. The file stays unchanged if the text does not match
exactly once.

## `run_command`

Runs a shell command in the workspace directory: `/bin/sh -c` on Unix and
`cmd.exe /D /S /C` on Windows.

| Argument | Meaning |
| --- | --- |
| `command` | Command line passed to the shell |

**Returns** `exit_code=N` on the first line, followed by the complete combined
stdout and stderr. A command that exits with a non-zero code is a normal result,
not a tool failure.

**Fails** when `command` is empty, when the shell cannot be started, and when
the output is not valid UTF-8.

The command runs with your user's permissions. The workspace rules for the file
tools do not limit it; see [Safety](../README.md#safety).
