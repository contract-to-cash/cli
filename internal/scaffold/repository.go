package scaffold

import (
	"fmt"
	"path/filepath"
)

// RepositoryData holds template data for the add repository command.
type RepositoryData struct {
	EntityName string
	EntityType string
}

// AddRepository scaffolds a new repository implementation.
func AddRepository(projectDir string, entityName string) error {
	data := &RepositoryData{
		EntityName: entityName,
	}

	infraDir := filepath.Join(projectDir, "internal", "infrastructure")

	files := []struct {
		tmpl   string
		output string
	}{
		{"templates/repository/repository.go.tmpl", filepath.Join(infraDir, entityName+"_repository.go")},
		{"templates/repository/repository_test.go.tmpl", filepath.Join(infraDir, entityName+"_repository_test.go")},
	}

	for _, f := range files {
		if err := RenderAndWrite(f.tmpl, f.output, data, false); err != nil {
			return fmt.Errorf("scaffold repository %s: %w", f.output, err)
		}
		rel, _ := filepath.Rel(projectDir, f.output)
		fmt.Printf("  created %s\n", rel)
	}
	return nil
}
