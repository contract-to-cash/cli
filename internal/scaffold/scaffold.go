package scaffold

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"golang.org/x/mod/modfile"

	"github.com/contract-to-cash/cli/internal/tpl"
)

// coreModulePath is the exact module path a project must depend on to be
// considered a contract-to-cash service project.
const coreModulePath = "github.com/contract-to-cash/core"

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
	// ModulePath is the project's own module path (the `module` directive).
	ModulePath string
	// CoreModule is set to coreModulePath when the project depends on
	// contract-to-cash/core (via a require or a replace directive), and is
	// empty otherwise. Callers treat a non-empty value as "depends on core".
	CoreModule string
}

// ParseGoMod reads a go.mod file and extracts the project's module path and
// whether it depends on github.com/contract-to-cash/core.
//
// It uses the canonical golang.org/x/mod/modfile parser rather than
// substring/field matching, so it does not misparse single-line require
// directives (`require github.com/contract-to-cash/core v0.1.0`) and does not
// false-positive on projects whose own module path merely contains the
// substring "contract-to-cash/core" (e.g. github.com/acme/contract-to-cash/core-tools).
//
// A dependency counts as core only when github.com/contract-to-cash/core is an
// exact require path OR the old path of a replace directive — the latter so
// that projects generated with `c2c init --core-path` (which pin core to a
// local checkout via replace) are still recognized.
//
// The returned error preserves the underlying cause (via %w) so callers can
// distinguish a missing file (os.ErrNotExist) from a read/parse failure.
func ParseGoMod(dir string) (*GoModInfo, error) {
	path := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read go.mod: %w", err)
	}

	f, err := modfile.Parse(path, data, nil)
	if err != nil {
		return nil, fmt.Errorf("parse go.mod: %w", err)
	}

	info := &GoModInfo{}
	if f.Module != nil {
		info.ModulePath = f.Module.Mod.Path
	}

	for _, req := range f.Require {
		if req.Mod.Path == coreModulePath {
			info.CoreModule = coreModulePath
			break
		}
	}
	// A local replace of core (e.g. from `c2c init --core-path`) also counts as
	// depending on core, even if there is no matching require line.
	if info.CoreModule == "" {
		for _, rep := range f.Replace {
			if rep.Old.Path == coreModulePath {
				info.CoreModule = coreModulePath
				break
			}
		}
	}
	return info, nil
}
