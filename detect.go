package main

import (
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

// lexerForFile picks the lexer for a non-Markdown file: well-known names first, then
// chroma's file-name patterns, then the shebang line. It returns nil when nothing
// fits, so the file is printed unchanged.
func lexerForFile(path string, data []byte) chroma.Lexer {
	if isSSHConfig(path) {
		return sshConfigLexer
	}
	base := filepath.Base(path)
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
	return shebangLexer(data)
}
