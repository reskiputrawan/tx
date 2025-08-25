# tx - Shell Function Manager

> Organize and manage your bash functions across different projects and contexts.

[![Go Version](https://img.shields.io/badge/go-1.24+-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

## Features

- **Profile-based organization** - Manage multiple sets of functions for different projects
- **Smart function discovery** - Auto-discovers functions with `@tx:export` annotations
- **Shell integration** - Seamless bash/zsh integration with tab completion
- **Fast caching** - Intelligent caching with change detection
- **Clean architecture** - Keeps your repositories clean, stores tx files separately

## Quick Start

### 1. Add a Profile

Point tx to a directory containing your bash functions:

```bash
tx profile add work ~/work/bash-functions
tx profile add personal ~/personal/scripts
```

### 2. Use a Profile

```bash
tx profile use work
```

### 3. Create Functions with Annotations

In your functions directory, create files with `@tx:export` annotations:

```bash
# ~/work/bash-functions/network.sh
#!/bin/bash

# @tx:export check_port Check if a port is open
check_port() {
    local host=${1:-localhost}
    local port=${2}
    nc -z "$host" "$port" 2>/dev/null
}

# @tx:export ports List all listening ports
ports() {
    lsof -iTCP -sTCP:LISTEN -n -P | awk 'NR==1 || /LISTEN/' | column -t
}
```

### 4. Sync and Use

```bash
# Discover functions and generate exports
tx sync

# List available functions
tx list
```

### 5. Shell Integration

Add to your `.bashrc` or `.zshrc`:

```bash
source <(tx init --shell)
```

This provides:
- **Tab completion** for tx commands
- **Function loading** after sync
- **tx wrapper** for enhanced functionality

## Usage

### Profile Management

```bash
# Add a profile
tx profile add <name> <path>

# List profiles
tx profile list

# Use a profile
tx profile use <name>

# Current profile
tx profile current

# Remove a profile
tx profile remove <name>
```

### Function Management

```bash
# Sync current profile
tx sync [--force]

# List functions
tx list [--category=network] [--paths]

# Show function source
tx show <function_name>

# Create new function template
tx new <category/function_name>
```

### Profile-specific Commands

```bash
# Use specific profile
tx --profile=work sync
tx --profile=personal list
```

## File Organization

tx keeps your repositories clean by storing its files separately:

```
Your Repository (untouched):
~/work/bash-functions/
├── network.sh
├── docker.sh
└── utils.sh

TX Files (separate):
~/.local/share/tx/
├── profiles/
│   └── work/
│       ├── cache/          # Function metadata cache
│       ├── generated/      # Generated scripts
│       └── workspace.json  # Workspace config
├── exports.sh              # Global function exports
└── profiles.json           # Profile registry
```

## Function Annotation Format

Mark functions for export using the `@tx:export` annotation:

```bash
# @tx:export function_name Optional description
function_name() {
    # Function implementation
}
```

**Example:**

```bash
#!/bin/bash

# @tx:export docker_cleanup Clean up Docker containers and images
docker_cleanup() {
    echo "Stopping containers..."
    docker stop $(docker ps -q) 2>/dev/null || true
    echo "Removing containers..."
    docker rm $(docker ps -aq) 2>/dev/null || true
    echo "Cleanup complete!"
}

# @tx:export docker_logs Follow logs with container selection
docker_logs() {
    local container
    container=$(docker ps --format "table {{.Names}}\t{{.Image}}" | fzf --header-lines=1 | awk '{print $1}')
    if [[ -n "$container" ]]; then
        docker logs -f "$container"
    fi
}
```

## Examples

### Development Workflow

```bash
# Set up work profile
tx profile add work ~/work/devops-scripts
tx profile use work

# Add your functions to ~/work/devops-scripts/
# Then sync and use
tx sync
tx list

# Functions are now available in your shell
check_port localhost 8080
docker_cleanup
```

### Multiple Profiles

```bash
# Different profiles for different contexts
tx profile add work ~/work/scripts
tx profile add personal ~/personal/utilities
tx profile add kubernetes ~/k8s/functions

# Switch between them
tx profile use kubernetes
tx sync
kubectl_deploy_app production

tx profile use work  
tx sync
check_ssl_cert example.com
```

### Function Discovery

```bash
# See what functions are available
tx list

# Output:
# > TX Found 5 functions:
# 
# - docker:cleanup (Clean up Docker containers and images)
# - docker:logs (Follow logs with container selection)  
# - network:check_port (Check if a port is open)
# - network:ports (List all listening ports)
# - utils:backup (Backup file with timestamp)

# Show function source
tx show check_port
```

## Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Profile       │───▶│   Function       │───▶│  Shell          │
│   Management    │    │   Discovery      │    │  Integration    │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                        │                       │
         ▼                        ▼                       ▼
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│  User Repos     │    │  TX Cache        │    │  Active Shell   │
│  (unchanged)    │    │  (metadata)      │    │  Session        │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

### Key Principles

- **Non-intrusive**: Your function repositories remain completely unchanged
- **Profile-based**: Organize functions by project or context
- **Fast**: Intelligent caching and change detection
- **Shell-native**: Functions work exactly like native bash functions

## Commands Reference

| Command | Description |
|---------|-------------|
| `tx profile add <name> <path>` | Add new profile |
| `tx profile use <name>` | Switch to profile |
| `tx profile list` | List all profiles |
| `tx sync` | Discover functions and generate exports |
| `tx list` | List available functions |
| `tx show <func>` | Show function source |
| `tx new <category/name>` | Create function template |
| `tx init` | Initialize workspace |
| `tx init --shell` | Shell integration script |

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Cobra](https://github.com/spf13/cobra) CLI framework
- Configuration management via [Viper](https://github.com/spf13/viper)

---

**tx** - Clean, profile-based shell function management.
