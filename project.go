package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func ListProjects() ([]string, error) {
	workDir := GetWorkDir()
	if workDir == "" {
		return nil, fmt.Errorf("work directory not configured")
	}

	entries, err := os.ReadDir(workDir)
	if err != nil {
		return nil, err
	}

	var projects []string
	for _, entry := range entries {
		if entry.IsDir() {
			projectPath := filepath.Join(workDir, entry.Name())
			goModPath := filepath.Join(projectPath, "go.mod")
			if _, err := os.Stat(goModPath); err == nil {
				projects = append(projects, entry.Name())
			}
		}
	}
	return projects, nil
}

func CreateProject(name string) error {
	workDir := GetWorkDir()
	if workDir == "" {
		return fmt.Errorf("work directory not configured")
	}

	projectPath := filepath.Join(workDir, name)
	if _, err := os.Stat(projectPath); err == nil {
		return fmt.Errorf("project '%s' already exists", name)
	}

	if err := os.MkdirAll(projectPath, 0755); err != nil {
		return err
	}

	mainContent := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	if err := os.WriteFile(filepath.Join(projectPath, "main.go"), []byte(mainContent), 0644); err != nil {
		return err
	}

	cmd := exec.Command("go", "mod", "init", name)
	cmd.Dir = projectPath
	if output, err := cmd.CombinedOutput(); err != nil {
		os.RemoveAll(projectPath)
		return fmt.Errorf("failed to run 'go mod init': %s\n%s", err, output)
	}

	fmt.Printf("✓ Project '%s' created at %s\n", name, projectPath)
	fmt.Println("  Run: cd", projectPath, "&& go run main.go")
	return nil
}

func RemoveProject(name string) error {
	workDir := GetWorkDir()
	if workDir == "" {
		return fmt.Errorf("work directory not configured")
	}

	projectPath := filepath.Join(workDir, name)
	if _, err := os.Stat(projectPath); os.IsNotExist(err) {
		return fmt.Errorf("project '%s' does not exist", name)
	}

	if err := os.RemoveAll(projectPath); err != nil {
		return err
	}

	fmt.Printf("✓ Project '%s' removed\n", name)
	return nil
}

func ProjectExists(name string) bool {
	workDir := GetWorkDir()
	if workDir == "" {
		return false
	}
	projectPath := filepath.Join(workDir, name)
	if _, err := os.Stat(projectPath); err == nil {
		goModPath := filepath.Join(projectPath, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return true
		}
	}
	return false
}

func GetProjectPath(name string) string {
	workDir := GetWorkDir()
	if workDir == "" {
		return ""
	}
	return filepath.Join(workDir, name)
}

func NormalizeName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	return name
}
