package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// sshConfigLexer highlights OpenSSH client and server configuration, which chroma
// does not ship a lexer for. Host/Match lines read as section headings.
var sshConfigLexer = chroma.MustNewLexer(
	&chroma.Config{Name: "SSH Config", CaseInsensitive: true},
	func() chroma.Rules {
		return chroma.Rules{
			"root": {
				{Pattern: `\s+`, Type: chroma.Text},
				{Pattern: `#.*`, Type: chroma.Comment},
				{Pattern: `(?:Host|Match)(?=[ \t=]|$)`, Type: chroma.Keyword, Mutator: chroma.Push("section")},
				{Pattern: `[A-Za-z][A-Za-z0-9]*`, Type: chroma.NameAttribute, Mutator: chroma.Push("value")},
				{Pattern: `.`, Type: chroma.Text},
			},
			"section": {
				{Pattern: `\n`, Type: chroma.Text, Mutator: chroma.Pop(1)},
				{Pattern: `[ \t=]+`, Type: chroma.Text},
				{Pattern: `[^\s]+`, Type: chroma.GenericHeading},
			},
			"value": {
				{Pattern: `\n`, Type: chroma.Text, Mutator: chroma.Pop(1)},
				{Pattern: `[ \t=]+`, Type: chroma.Text},
				{Pattern: `"[^"\n]*"`, Type: chroma.LiteralString},
				{Pattern: `(?:yes|no|ask|none|any|auto|always|confirm|force)(?=\s|$)`, Type: chroma.KeywordConstant},
				{Pattern: `\d+(?=\s|$)`, Type: chroma.LiteralNumber},
				{Pattern: `[^\s"]+`, Type: chroma.LiteralString},
				{Pattern: `"`, Type: chroma.Text},
			},
		}
	},
)

// lexerNames maps file names that chroma does not recognise (or gets wrong) to the
// name of the lexer that fits them.
var lexerNames = map[string]string{
	".profile":       "bash",
	".zprofile":      "bash",
	".zshenv":        "bash",
	".zlogin":        "bash",
	".zlogout":       "bash",
	".bash_login":    "bash",
	".bash_logout":   "bash",
	".bash_aliases":  "bash",
	"brewfile":       "ruby",
	".npmrc":         "ini",
	".yarnrc":        "ini",
	".pypirc":        "ini",
	".gitmodules":    "ini",
	".gitattributes": "bash",
	".gitignore":     "bash",
	".dockerignore":  "bash",
	// *.mod matches an unrelated lexer; an empty name prints the file unstyled.
	"go.mod": "",
}

// shebangLexers maps interpreters to lexer names where the two differ.
var shebangLexers = map[string]string{
	"node":   "javascript",
	"nodejs": "javascript",
	"deno":   "typescript",
	"bun":    "typescript",
	"dash":   "bash",
	"ksh":    "bash",
	"ash":    "bash",
}

var trailingVersion = regexp.MustCompile(`[0-9.]+$`)

func isSSHConfig(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	if base == "ssh_config" || base == "sshd_config" {
		return true
	}
	dir := strings.ToLower(filepath.Base(filepath.Dir(path)))
	switch dir {
	case ".ssh":
		return base == "config"
	case "ssh_config.d", "sshd_config.d", "config.d":
		return strings.HasSuffix(base, ".conf") || !strings.Contains(base, ".")
	}
	return false
}

// shebangLexer picks a lexer from a "#!" first line, e.g. "#!/usr/bin/env python3".
func shebangLexer(data []byte) chroma.Lexer {
	if len(data) < 3 || data[0] != '#' || data[1] != '!' {
		return nil
	}
	line := string(data[2:])
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}
	interpreter := filepath.Base(fields[0])
	if interpreter == "env" {
		interpreter = ""
		for _, f := range fields[1:] {
			// Skip env's own flags and VAR=value assignments.
			if strings.HasPrefix(f, "-") || strings.Contains(f, "=") {
				continue
			}
			interpreter = filepath.Base(f)
			break
		}
	}
	if interpreter == "" {
		return nil
	}
	for _, name := range []string{interpreter, trailingVersion.ReplaceAllString(interpreter, "")} {
		if mapped, ok := shebangLexers[name]; ok {
			name = mapped
		}
		if name == "" {
			continue
		}
		if l := lexers.Get(name); l != nil {
			return l
		}
	}
	return nil
}

// dirLexers maps "<parent directory>/<file name>" to a lexer name, for tools that
// keep an extensionless file in a well-known folder.
var dirLexers = map[string]string{
	".kube/config":     "yaml",
	".aws/config":      "ini",
	".aws/credentials": "ini",
	".git/config":      "ini",
	"git/config":       "ini",
	".docker/config":   "json",
	".cargo/config":    "toml",
}

var (
	yamlLine = regexp.MustCompile(`^\s*(?:-\s+)?(?:[\w./-]+|"[^"]*"|'[^']*'):(?:\s|$)|^\s*-\s+\S|^---\s*$|^\.\.\.\s*$`)
	iniHead  = regexp.MustCompile(`^\s*\[[^\]]+\]\s*$`)
	iniLine  = regexp.MustCompile(`^\s*[\w.-]+\s*=`)
)

// significantLines returns up to max non-blank, non-comment lines from the start of data.
func significantLines(data []byte, max int) []string {
	if len(data) > 64<<10 {
		data = data[:64<<10]
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}
		out = append(out, strings.TrimRight(line, "\r"))
		if len(out) == max {
			break
		}
	}
	return out
}

// sniffLexer recognises JSON, XML, YAML and INI by content, for files whose name
// says nothing. It is deliberately strict: every sampled line has to fit the format.
func sniffLexer(data []byte) chroma.Lexer {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil
	}
	switch {
	case (trimmed[0] == '{' || trimmed[0] == '[') && json.Valid([]byte(trimmed)):
		return lexers.Get("json")
	case strings.HasPrefix(trimmed, "<?xml"):
		return lexers.Get("xml")
	}

	lines := significantLines(data, 40)
	if len(lines) == 0 {
		return nil
	}
	if iniHead.MatchString(lines[0]) {
		for _, line := range lines[1:] {
			if !iniHead.MatchString(line) && !iniLine.MatchString(line) {
				return nil
			}
		}
		return lexers.Get("ini")
	}
	// A single "word: text" line is as likely prose as YAML, so ask for more.
	if len(lines) < 2 {
		return nil
	}
	keys := 0
	for _, line := range lines {
		if !yamlLine.MatchString(line) {
			return nil
		}
		if strings.Contains(line, ":") {
			keys++
		}
	}
	if keys == 0 {
		return nil
	}
	return lexers.Get("yaml")
}

// lexerForFile picks the lexer for a non-Markdown file: well-known names and folders
// first, then chroma's file-name patterns, the shebang line, and last the content
// itself. It returns nil when nothing fits, so the file is printed unchanged.
func lexerForFile(path string, data []byte) chroma.Lexer {
	if isSSHConfig(path) {
		return sshConfigLexer
	}
	base := filepath.Base(path)
	inDir := strings.ToLower(filepath.Base(filepath.Dir(path)) + "/" + base)
	if name, ok := dirLexers[inDir]; ok {
		if l := lexers.Get(name); l != nil {
			return l
		}
	}
	if name, ok := lexerNames[strings.ToLower(base)]; ok {
		if name == "" {
			return nil
		}
		if l := lexers.Get(name); l != nil {
			return l
		}
	}
	if l := lexers.Match(base); l != nil {
		return l
	}
	if l := shebangLexer(data); l != nil {
		return l
	}
	return sniffLexer(data)
}
