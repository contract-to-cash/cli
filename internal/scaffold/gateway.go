package scaffold

import (
	"fmt"
	"path/filepath"
)

// GatewayData holds template data for the add gateway command.
type GatewayData struct {
	Name    string
	Methods []string
}

// AddGateway scaffolds a new payment gateway adapter.
func AddGateway(projectDir string, name string, methods []string) error {
	data := &GatewayData{
		Name:    name,
		Methods: methods,
	}

	infraDir := filepath.Join(projectDir, "internal", "infrastructure")

	files := []struct {
		tmpl   string
		output string
	}{
		{"templates/gateway/gateway.go.tmpl", filepath.Join(infraDir, "gateway_"+name+".go")},
		{"templates/gateway/gateway_test.go.tmpl", filepath.Join(infraDir, "gateway_"+name+"_test.go")},
	}

	for _, f := range files {
		if err := RenderAndWrite(f.tmpl, f.output, data, false); err != nil {
			return fmt.Errorf("scaffold gateway %s: %w", f.output, err)
		}
		rel, _ := filepath.Rel(projectDir, f.output)
		fmt.Printf("  created %s\n", rel)
	}
	return nil
}
