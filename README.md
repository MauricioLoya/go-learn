# go-learn

CLI tool to reduce friction when learning Go (or other languages).

## Quick Start

```bash
go-learn                 # Interactive menu
go-learn new <name>     # Create new project
go-learn rm <name>     # Remove project
go-learn list           # List projects
go-learn config         # Show configuration
go-learn config set ~/Developer/go-projects  # Change workdir
go-learn help           # Show help
```

## Installation

### 1. Clone or create the project directory

```bash
# If you have the repo:
git clone <repo-url> ~/Developer/go-learn

# Or if you're starting from scratch:
mkdir -p ~/Developer/go-learn
cd ~/Developer/go-learn
go mod init go-learn
# (then add config.go, main.go, project.go files)
```

### 2. Build and install

```bash
cd ~/Developer/go-learn
go build -o go-learn .
mv go-learn /usr/local/bin/
```

`/usr/local/bin` is in your system's PATH, so `go-learn` will be accessible from any directory.

### 3. Update after making changes

If you modify the source code and want to update the installed command:

```bash
cd ~/Developer/go-learn
go build -o /usr/local/bin/go-learn .
```

This rebuilds the binary and overwrites the installed version.

## How It Works

### First Run
On first run, it asks for your **work directory** - the folder where all projects will be created. This is saved in `~/.go-learn.json`.

### Project Creation
When you create a new project:
1. Creates a folder in your work directory
2. Creates `main.go` with a Hello World template
3. Runs `go mod init` to initialize the Go module

### Configuration
- Config file: `~/.go-learn.json`
- Work directory: Defaults to whatever you set (e.g., `~/Developer/go-projects`)

## Project Structure

```
~/Developer/go-learn/
├── main.go      # CLI entry point + interactive menu
├── config.go   # Config management (~/.go-learn.json)
├── project.go  # Create/list/remove projects
├── go.mod      # Go module definition
└── README.md   # This file
```

## Supported Languages

Currently Go only. The tool is designed to be extended to other languages.
