# ccp — Claude Code Profiles

Launch Claude Code with preset environment variables and CLI flags.

Switching Claude Code between providers (your subscription, OpenRouter, a local Ollama model) means juggling
`ANTHROPIC_*` variables and flags by hand. `ccp` keeps each setup as a named profile and launches it in one command,
or from an interactive menu.

## Features

- **Profiles in one YAML file:** environment variables, extra CLI flags and a working directory per profile.
- **Interactive TUI** (Bubble Tea) when run without arguments; direct launch with `ccp <profile>`.
- **Pass-through arguments:** everything after `--` goes to `claude` unchanged.
- **Manage from the CLI:** list, add, edit in `$EDITOR`, remove.
- **Distributed** through a Homebrew tap and `go install`.

## Install

### Homebrew

```bash
brew tap samsa0201/tap
brew trust samsa0201/tap
brew install ccp
```

### Go

```bash
go install github.com/samsa0201/ccp@latest
```

### From source

```bash
git clone https://github.com/samsa0201/ccp.git
cd ccp
go build -o ccp .
sudo mv ccp /usr/local/bin/
```

## Usage

```bash
ccp                    # Interactive TUI menu
ccp <profile>          # Launch directly
ccp <profile> -- -p "hi"  # Pass args through to claude
ccp list               # List profiles
ccp add <name>         # Create profile
ccp edit <name>        # Edit in $EDITOR
ccp rm <name>          # Remove profile
ccp config             # Edit config file
```

## Config

Profiles are stored in `~/.config/ccp/profiles.yaml`:

```yaml
profiles:
  default:
    description: "Default Claude (current subscription)"

  openrouter:
    description: "DeepSeek via OpenRouter"
    env:
      ANTHROPIC_BASE_URL: "https://openrouter.ai/api/v1"
      ANTHROPIC_API_KEY: "sk-or-..."
      ANTHROPIC_MODEL: "deepseek/deepseek-v4"

  local:
    description: "Local Ollama"
    env:
      ANTHROPIC_BASE_URL: "http://localhost:11434/v1"
      ANTHROPIC_API_KEY: "dummy"
      ANTHROPIC_MODEL: "llama3"
    flags:
      - "--effort"
      - "high"
    working_dir: "~/projects"
```

## Authentication

ccp always writes the key as `ANTHROPIC_API_KEY` in profiles. When the profile
points at a non-Anthropic endpoint (OpenRouter, 9router, self-hosted proxies,
Ollama, …), ccp automatically translates it to `ANTHROPIC_AUTH_TOKEN` before
launching Claude Code.

Why: Claude Code sends `ANTHROPIC_API_KEY` as the `x-api-key` header (the
official Anthropic scheme), but most router gateways only accept
`Authorization: Bearer`, which is what `ANTHROPIC_AUTH_TOKEN` produces. Without
this translation those gateways reject the request with a 401 that Claude Code
surfaces as "apikey invalid".

Rules:
- Base URL is `https://api.anthropic.com` (or empty) → key stays
  `ANTHROPIC_API_KEY`.
- Base URL is anything else and no `ANTHROPIC_AUTH_TOKEN` is set → the key
  value is copied to `ANTHROPIC_AUTH_TOKEN` and `ANTHROPIC_API_KEY` is removed.
- An explicit `ANTHROPIC_AUTH_TOKEN` in the profile always wins.

Profile fields: `description`, `env` (variables set for the claude process), `flags` (extra CLI arguments) and
`working_dir` (where claude starts). Keep API keys out of shared dotfiles; the file lives only on your machine.
