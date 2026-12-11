# OpslyMD CLI

Read Markdown in your terminal with `opslymd`, a standalone Go binary from the [Opsly MD project](https://github.com/iaminci/opsly-md).

```sh
opslymd README.md
```

![Terminal demo comparing raw Markdown with opslymd output, including a table, task list, highlighted JSON, and a masked secure block](assets/opslymd-demo.gif)

## Install

### Homebrew

```sh
brew install iaminci/tap/opslymd
```

### Release binaries

Download and extract the archive for macOS, Linux, or Windows (`amd64` or `arm64`). Put `opslymd` (`opslymd.exe` on Windows) in a directory on your `PATH`. Each release includes `checksums.txt`. [GitHub Releases](https://github.com/iaminci/opslymd-cli/releases)

### Go 1.26 or later

```sh
go install github.com/iaminci/opslymd-cli@latest
opslymd-cli --version
```

`go install` names the executable `opslymd-cli`. Run it under that name or rename it to `opslymd`.

### Build from source

Requires Go 1.26 or later.

```sh
git clone https://github.com/iaminci/opslymd-cli.git
cd opslymd-cli
go build -o opslymd .
./opslymd README.md
```

## Usage

```text
opslymd [options] [file ...]
```

| Example | What it does |
| --- | --- |
| `opslymd README.md` | Render a Markdown file. |
| `opslymd README.md LICENSE` | Read files in the order given. |
| `cat README.md \| opslymd` | Render piped input as Markdown. |
| `git show HEAD:README.md \| opslymd -` | Explicitly read Markdown from standard input. |
| `opslymd --width 72 README.md` | Set the wrapping width to 72 columns. |
| `opslymd --color README.md \| less -R` | Keep ANSI colors in a pager. |
| `opslymd --no-color README.md > preview.txt` | Save the terminal rendering as plain text. |
| `opslymd main.go` | Print a source file with syntax highlighting when color is enabled. |

File extensions `.md`, `.markdown`, `.mdown`, `.mkd`, and `.mdx` are recognized as Markdown, regardless of case. For other files, `opslymd` works like `cat` and adds highlighting when color is enabled and it recognizes the extension, filename, or shebang. This includes extensionless files such as `Brewfile`, `~/.ssh/config`, and `~/.kube/config`. When the name gives nothing away, it checks whether the content is JSON, YAML, INI, or XML.

With no file arguments, `opslymd` reads piped or redirected input as Markdown. Run `opslymd -- -notes.md` to read a filename that begins with a dash.

### Options

| Option | Behavior |
| --- | --- |
| `-w N`, `--width N`, `--width=N` | Set the wrapping width to an integer of at least 20. The default is the terminal width up to 120 columns, or 80 when the terminal width is unavailable. Code blocks are left unwrapped. |
| `--color` | Force ANSI colors, including in pipes. |
| `--no-color` | Disable ANSI colors. |
| `--reveal` | Show the contents of Opsly secure fences. |
| `-v`, `--version` | Print the version. |
| `-h`, `--help` | Show command help. |

By default, color is enabled for terminal output when `TERM` is anything other than `dumb`. A nonempty `NO_COLOR` disables it. Otherwise, `FORCE_COLOR=0` disables color and any other nonempty `FORCE_COLOR` value enables it. An explicit color option takes precedence over the environment.

## Markdown rendering

- Headings, blockquotes, lists, links, and footnotes are laid out for terminal reading. GitHub Flavored Markdown adds tables, task lists, strikethrough, and autolinks.
- Fenced code blocks use syntax highlighting for recognized language tags. Valid `json` fences are formatted with two-space indentation, and directory trees drawn with characters such as `├──` and `└──` keep their layout.
- Inline and display math show the LaTeX source. Mermaid diagrams appear as fenced code, and images appear as alt text and URLs. The browser app typesets equations with KaTeX and renders Mermaid diagrams. [Open Opsly MD](https://md.opsly.dev)

### Opsly secure fences

Use the `secure` language tag to mask a block in the rendered output by default.

````markdown
```secure
example value
```
````

Run `opslymd --reveal notes.md` to include the block contents in the output. Masking only affects the rendered output. The Markdown file still contains the block in plain text. For a passphrase-encrypted Opsly MD document, unlock it in the web app and export a decrypted Markdown copy before opening it in the CLI.

## License

[MIT](LICENSE)
