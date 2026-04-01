package scaffold

import (
	"fmt"
	"path/filepath"
	"strings"
)

// PluginData holds template data for the add plugin command.
type PluginData struct {
	Name          string
	Hooks         []HookMeta
	NeedsContract bool
}

// AddPlugin scaffolds a new plugin in the current project.
func AddPlugin(projectDir string, name string, hookNames []string) error {
	hooks := make([]HookMeta, 0, len(hookNames))
	needsContract := false
	for _, hn := range hookNames {
		h := HookByName(hn)
		if h == nil {
			return fmt.Errorf("unknown hook %q; valid hooks: %s", hn, strings.Join(HookNames(), ", "))
		}
		hooks = append(hooks, *h)
		if strings.HasPrefix(hn, "contract-") {
			needsContract = true
		}
	}

	data := &PluginData{
		Name:          name,
		Hooks:         hooks,
		NeedsContract: needsContract,
	}

	pluginDir := filepath.Join(projectDir, "internal", "plugin")

	files := []struct {
		tmpl   string
		output string
	}{
		{"templates/plugin/plugin.go.tmpl", filepath.Join(pluginDir, name+".go")},
		{"templates/plugin/plugin_test.go.tmpl", filepath.Join(pluginDir, name+"_test.go")},
	}

	for _, f := range files {
		if err := RenderAndWrite(f.tmpl, f.output, data, false); err != nil {
			return fmt.Errorf("scaffold plugin %s: %w", f.output, err)
		}
		rel, _ := filepath.Rel(projectDir, f.output)
		fmt.Printf("  created %s\n", rel)
	}
	return nil
}
