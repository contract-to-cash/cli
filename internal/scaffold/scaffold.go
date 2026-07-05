package scaffold

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/contract-to-cash/cli/internal/tpl"
)

// CompatibleCoreVersion is the contract-to-cash/core version that
// the current templates are tested against. Bump this when templates
// are updated to match a new core API.
const CompatibleCoreVersion = "v0.1.0"

//go:embed templates/*
var templateFS embed.FS

// Render parses and executes a template from the embedded FS.
func Render(tmplPath string, data any) ([]byte, error) {
	content, err := templateFS.ReadFile(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("read template %s: %w", tmplPath, err)
	}

	t, err := template.New(filepath.Base(tmplPath)).Funcs(tpl.FuncMap()).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("parse template %s: %w", tmplPath, err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("execute template %s: %w", tmplPath, err)
	}
	return buf.Bytes(), nil
}

// WriteFile writes content to outputPath, creating directories as needed.
// It will not overwrite existing files unless force is true.
func WriteFile(outputPath string, content []byte, force bool) error {
	if !force {
		if _, err := os.Stat(outputPath); err == nil {
			return fmt.Errorf("file already exists: %s (remove it and re-run to regenerate)", outputPath)
		}
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", outputPath, err)
	}

	if err := os.WriteFile(outputPath, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outputPath, err)
	}
	return nil
}

// RenderAndWrite renders a template and writes the result to outputPath.
// Generated Go files are run through gofmt so the output is always canonical,
// independent of template whitespace.
func RenderAndWrite(tmplPath, outputPath string, data any, force bool) error {
	content, err := Render(tmplPath, data)
	if err != nil {
		return err
	}
	if strings.HasSuffix(outputPath, ".go") {
		formatted, ferr := format.Source(content)
		if ferr != nil {
			return fmt.Errorf("gofmt %s: %w", outputPath, ferr)
		}
		content = formatted
	}
	return WriteFile(outputPath, content, force)
}

// GoModInfo holds information parsed from a go.mod file.
type GoModInfo struct {
	ModulePath string
	CoreModule string
}

// ParseGoMod reads a go.mod file and extracts the module path and core dependency.
func ParseGoMod(dir string) (*GoModInfo, error) {
	path := filepath.Join(dir, "go.mod")
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open go.mod: %w", err)
	}
	defer func() { _ = f.Close() }()

	info := &GoModInfo{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			info.ModulePath = strings.TrimPrefix(line, "module ")
		}
		// Only the require line carries the core module path. Skip comments and
		// the replace directive: a go.mod generated with --core-path also
		// mentions contract-to-cash/core in a comment and a replace directive,
		// and those must not overwrite the module path parsed from require.
		if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "replace ") {
			continue
		}
		if strings.Contains(line, "contract-to-cash/core") {
			fields := strings.Fields(line)
			if len(fields) >= 1 {
				info.CoreModule = fields[0]
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan go.mod: %w", err)
	}
	return info, nil
}
