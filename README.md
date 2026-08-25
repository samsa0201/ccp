# ccp — Claude Code Profiles

Launch Claude Code with preset environment variables and CLI flags.

## Install

```bash
brew install samsa/tap/ccp
```

Or build from source:

```bash
go install github.com/samsa/ccp@latest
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
