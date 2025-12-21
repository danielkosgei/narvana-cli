# Narvana CLI

Command-line interface and TUI dashboard for managing Narvana applications.

## Installation

### From Source

```bash
# Enter development shell
nix develop

# Build and install
make install
```

The binary is installed to `~/.local/bin/narvana`.

### Quick Build

```bash
make build
./bin/narvana --help
```

## Usage

### TUI Dashboard

```bash
# Launch the interactive dashboard
narvana apps
```

The TUI provides:
- Application list with status
- Service management
- Deployment controls
- Log viewing
- Secret management

### CLI Commands

```bash
# Authentication
narvana auth login --api-url http://localhost:8080

# Applications
narvana apps list
narvana apps create my-app

# Services
narvana services add my-app --name api --git-repo https://github.com/user/repo
narvana services list my-app
narvana services deploy my-app api

# Deployments
narvana deploy my-app

# Logs
narvana logs my-app
narvana logs my-app --service api --tail 100
```

## Configuration

The CLI stores configuration in `~/.config/narvana/config.yaml`:

```yaml
api_url: http://localhost:8080
token: <your-auth-token>
```

Or use environment variables:

```bash
export NARVANA_API_URL=http://localhost:8080
export NARVANA_TOKEN=<your-token>
```

## Development

```bash
# Enter dev shell
nix develop

# Run TUI against local control plane
make dev

# Run tests
make test
```

## Keyboard Shortcuts (TUI)

| Key | Action |
|-----|--------|
| `↑/↓` | Navigate |
| `Enter` | Select/Confirm |
| `c` | Create new |
| `d` | Deploy |
| `s` | Scale |
| `r` | Restart |
| `l` | View logs |
| `?` | Help |
| `q/Esc` | Back/Quit |
