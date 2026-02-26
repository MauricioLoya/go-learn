package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) > 1 {
		handleArgs(os.Args[1:])
		return
	}
	runInteractive()
}

func handleArgs(args []string) {
	cmd := args[0]

	switch cmd {
	case "new", "create":
		if len(args) < 2 {
			fmt.Println("Usage: go-learn new <project-name>")
			os.Exit(1)
		}
		name := NormalizeName(args[1])
		if err := CreateProject(name); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}

	case "rm", "remove", "delete":
		if len(args) < 2 {
			fmt.Println("Usage: go-learn rm <project-name>")
			os.Exit(1)
		}
		name := args[1]
		if err := RemoveProject(name); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}

	case "list", "ls":
		projects, err := ListProjects()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		if len(projects) == 0 {
			fmt.Println("No projects found.")
			return
		}
		for _, p := range projects {
			fmt.Println(p)
		}

	case "config":
		if len(args) > 1 && args[1] == "set" && len(args) >= 3 {
			dir := strings.Join(args[2:], " ")
			if err := SetWorkDir(dir); err != nil {
				fmt.Fprintln(os.Stderr, "Error:", err)
				os.Exit(1)
			}
			fmt.Printf("Work directory set to: %s\n", dir)
			return
		}
		workDir := GetWorkDir()
		if workDir == "" {
			fmt.Println("Work directory not configured.")
			fmt.Println("Run: go-learn config set <directory>")
			os.Exit(1)
		}
		fmt.Println("Work directory:", workDir)

	case "help", "--help", "-h":
		printHelp()

	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`go-learn - Manage your Go learning projects

Usage:
  go-learn                 Open interactive menu
  go-learn new <name>      Create a new project
  go-learn rm <name>       Remove a project
  go-learn list            List all projects
  go-learn config          Show current config
  go-learn config set <dir> Set work directory
  go-learn help            Show this help

Examples:
  go-learn new my-project
  go-learn rm old-project
  go-learn config set ~/Developer/go-projects`)
}

func runInteractive() {
	workDir := GetWorkDir()
	if workDir == "" {
		fmt.Println("Welcome to go-learn!")
		fmt.Println("First, let's set up your work directory.")
		fmt.Println("This is where all your projects will be created.")
		fmt.Print("\nEnter work directory path (e.g., ~/Developer/go-projects): ")

		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			input = os.ExpandEnv("$HOME/Developer/go-projects")
		}

		if err := SetWorkDir(input); err != nil {
			fmt.Fprintln(os.Stderr, "Error saving config:", err)
			os.Exit(1)
		}
		fmt.Printf("\n✓ Work directory set to: %s\n\n", input)
		workDir = GetWorkDir()
	}

	for {
		fmt.Println("┌─────────────────────────────────┐")
		fmt.Println("│     GO-LEARN - Go Projects     │")
		fmt.Println("├─────────────────────────────────┤")
		fmt.Printf("│ Work Directory: %-22s│\n", truncate(workDir, 22))

		projects, err := ListProjects()
		if err != nil {
			fmt.Printf("│ Error: %-27s│\n", err)
		} else if len(projects) == 0 {
			fmt.Println("│                                 │")
			fmt.Println("│   No projects yet.             │")
		} else {
			fmt.Println("│                                 │")
			for _, p := range projects {
				fmt.Printf("│   • %-27s│\n", truncate(p, 27))
			}
		}
		fmt.Println("│                                 │")
		fmt.Println("├─────────────────────────────────┤")
		fmt.Println("│ [N] New project                 │")
		fmt.Println("│ [E] Remove project              │")
		fmt.Println("│ [L] List projects               │")
		fmt.Println("│ [C] Change work directory       │")
		fmt.Println("│ [Q] Quit                        │")
		fmt.Println("└─────────────────────────────────┘")

		fmt.Print("> ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.ToUpper(strings.TrimSpace(input))

		fmt.Println()

		switch input {
		case "", "?":
			continue

		case "N":
			fmt.Print("Project name: ")
			nameInput, _ := reader.ReadString('\n')
			name := NormalizeName(strings.TrimSpace(nameInput))
			if name == "" {
				fmt.Println("Invalid name.")
				continue
			}
			if err := CreateProject(name); err != nil {
				fmt.Println("Error:", err)
			}

		case "E":
			fmt.Print("Project name to remove: ")
			nameInput, _ := reader.ReadString('\n')
			name := strings.TrimSpace(nameInput)
			if name == "" {
				fmt.Println("Invalid name.")
				continue
			}
			if !ProjectExists(name) {
				fmt.Printf("Project '%s' does not exist.\n", name)
				continue
			}
			fmt.Printf("Are you sure you want to delete '%s'? (y/N): ", name)
			confirm, _ := reader.ReadString('\n')
			if strings.TrimSpace(strings.ToLower(confirm)) == "y" {
				if err := RemoveProject(name); err != nil {
					fmt.Println("Error:", err)
				}
			} else {
				fmt.Println("Cancelled.")
			}

		case "L":
			projects, err := ListProjects()
			if err != nil {
				fmt.Println("Error:", err)
			} else if len(projects) == 0 {
				fmt.Println("No projects found.")
			} else {
				fmt.Println("Projects:")
				for _, p := range projects {
					path := GetProjectPath(p)
					fmt.Printf("  • %s\n    %s\n", p, path)
				}
			}

		case "C":
			fmt.Print("Enter new work directory: ")
			newDir, _ := reader.ReadString('\n')
			newDir = strings.TrimSpace(newDir)
			if newDir == "" {
				fmt.Println("Invalid directory.")
				continue
			}
			if err := SetWorkDir(newDir); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Printf("Work directory updated to: %s\n", newDir)
			workDir = newDir

		case "Q", "QUIT", "EXIT":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option.")
		}
		fmt.Println()
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "…"
}
