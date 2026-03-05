# nab

> A fast, agent-friendly CLI for [You Need A Budget](https://www.ynab.com) — built for humans and AI agents.

[![CI](https://github.com/gtg922r/nab/actions/workflows/ci.yml/badge.svg)](https://github.com/gtg922r/nab/actions/workflows/ci.yml)
[![Release](https://github.com/gtg922r/nab/actions/workflows/release.yml/badge.svg?event=push)](https://github.com/gtg922r/nab/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8.svg)](https://go.dev)

---

**nab** gives you complete access to the YNAB API from your terminal. It's designed from the ground up to be equally effective for human users typing commands and for AI/LLM agents operating programmatically.

Inspired by the [Google Workspace CLI](https://github.com/googleworkspace/cli) philosophy: *"Human DX optimizes for discoverability and forgiveness. Agent DX optimizes for predictability and defense-in-depth."*

```bash
# Quick budget overview
nab budget list -o table

# Recent transactions
nab transaction list --since 2024-01-01 --fields id,date,amount,payee_name

# Create a transaction (agent-friendly JSON path)
nab transaction create --json '{"account_id":"...","date":"2024-01-15","amount":-50000,"payee_name":"Grocery Store"}'

# Introspect the API schema
nab schema transaction
```

## Key Features

- **Agent-first, human-friendly** — JSON output by default; `--output table` for humans
- **Schema introspection** — `nab schema <resource>` lets agents self-serve API knowledge
- **Input hardening** — validates all inputs assuming adversarial/hallucinated data
- **Dry-run safety** — `--dry-run` previews mutations without executing
- **Context window discipline** — `--fields` to limit output size
- **Agent skills** — ships 7+ SKILL.md files for LLM agent integration
- **Full YNAB coverage** — budgets, accounts, categories, transactions, payees, months, scheduled transactions
- **Cross-platform** — Linux & macOS binaries, single static binary

---

## Quick Start

### Install

**From GitHub Releases** (recommended):

```bash
# Linux (amd64)
curl -sL https://github.com/gtg922r/nab/releases/latest/download/nab_linux_amd64.tar.gz | tar xz
sudo mv nab /usr/local/bin/

# macOS (Apple Silicon)
curl -sL https://github.com/gtg922r/nab/releases/latest/download/nab_darwin_arm64.zip -o nab.zip
unzip nab.zip && sudo mv nab /usr/local/bin/

# macOS (Intel)
curl -sL https://github.com/gtg922r/nab/releases/latest/download/nab_darwin_amd64.zip -o nab.zip
unzip nab.zip && sudo mv nab /usr/local/bin/
```

**From source**:

```bash
go install github.com/gtg922r/nab@latest
```

### Authenticate

Get a [Personal Access Token](https://app.ynab.com/settings/developer) from YNAB → Account Settings → Developer Settings.

```bash
# Option 1: Environment variable (recommended for agents)
export YNAB_ACCESS_TOKEN="your-token-here"

# Option 2: Interactive setup (saves to ~/.config/nab/config.toml)
nab auth setup

# Verify it works
nab auth status
```

### Your First Commands

```bash
nab budget list                          # list all budgets (JSON)
nab account list -o table                # accounts as a table
nab transaction list --since 2024-06-01  # recent transactions
nab schema transaction                   # see what the API accepts
```

---

## Command Reference

### Global Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--budget` | `-b` | `last-used` | Budget ID or `last-used` |
| `--output` | `-o` | `json` | Output format: `json`, `table`, `csv`, `ndjson` |
| `--fields` | | | Comma-separated fields to include |
| `--dry-run` | | `false` | Preview mutations without executing |
| `--yes` | `-y` | `false` | Skip confirmation prompts |
| `--quiet` | `-q` | `false` | Suppress non-essential output |
| `--verbose` | `-v` | `false` | Enable debug output |
| `--no-color` | | `false` | Disable colored output |
| `--config` | | | Custom config file path |

### Auth

```bash
nab auth setup                # interactive token setup
nab auth status               # show auth status
```

### Budgets

```bash
nab budget list               # list all budgets
nab budget get                # get current budget detail
nab budget get <id>           # get specific budget
nab budget settings           # get budget settings (date/currency format)
```

### Accounts

```bash
nab account list                                    # list all accounts
nab account get <id>                                # get account detail
nab account create --json '{"name":"Savings","type":"savings","balance":0}'
```

### Categories

```bash
nab category list                                   # list categories (grouped)
nab category get <id>                               # get category detail
nab category create --json '{"name":"Dining","category_group_id":"..."}'
nab category update <id> --json '{"name":"Dining Out"}'
nab category budget <id> 2024-01-01 150000          # assign $150 for January
```

### Transactions

```bash
# List with filters
nab transaction list --since 2024-01-01
nab transaction list --type unapproved
nab transaction list --account <id>
nab transaction list --category <id> --since 2024-06-01

# Delta polling: only changes since last call
nab transaction list --since-last
nab transaction list --since-last --output ndjson

# Get detail
nab transaction get <id>

# Create (JSON — agent path)
nab transaction create --json '{
  "account_id": "...",
  "date": "2024-01-15",
  "amount": -50000,
  "payee_name": "Grocery Store",
  "category_id": "...",
  "memo": "Weekly shopping"
}'

# Create (convenience flags — human path)
nab transaction create \
  --account <id> --date 2024-01-15 \
  --amount -50.00 --payee "Grocery Store" \
  --memo "Weekly shopping"

# Update
nab transaction update <id> --json '{"memo": "Updated memo"}'

# Delete (asks for confirmation)
nab transaction delete <id>

# Delete (skip confirmation)
nab transaction delete <id> --yes

# Import from linked accounts
nab transaction import
```

### Payees

```bash
nab payee list                                      # list all payees
nab payee get <id>                                  # get payee detail
nab payee update <id> --json '{"name":"New Name"}'   # rename payee
```

### Months

```bash
nab month list                 # list all budget months
nab month get 2024-01-01       # get month with category breakdown
nab month get current          # current month
```

### Scheduled Transactions

```bash
nab scheduled list
nab scheduled get <id>
nab scheduled create --json '{
  "account_id": "...",
  "date": "2024-02-01",
  "amount": -100000,
  "frequency": "monthly",
  "payee_name": "Landlord"
}'
nab scheduled update <id> --json '{"amount": -105000}'
nab scheduled delete <id>
```

### Schema Introspection

```bash
nab schema list                # list all available schemas
nab schema transaction         # full schema: fields, endpoints, examples
nab schema account             # account schema
```

### Configuration

```bash
nab config show                # display config (token masked)
nab config set default_budget last-used
nab config set default_output table
nab config set access_token "your-token"
```

---

## Output Formats

### JSON (default)

Machine-readable, wrapped in a `data` envelope:

```bash
$ nab account list
{"data": [{"id": "abc-123", "name": "Checking", "balance": 1500000, ...}]}
```

### Table

Human-readable with formatted currencies:

```bash
$ nab account list -o table
ID          NAME        TYPE       BALANCE     ON BUDGET  CLOSED
abc-123     Checking    checking   $1,500.00   yes        no
def-456     Savings     savings    $5,000.00   yes        no
```

### CSV

For spreadsheets and piping:

```bash
$ nab account list -o csv
id,name,type,balance,on_budget,closed
abc-123,Checking,checking,1500000,true,false
def-456,Savings,savings,5000000,true,false
```

### NDJSON

Newline-delimited JSON — one record per line, no envelope. Ideal for streaming through `jq` or line-oriented processing:

```bash
$ nab transaction list -o ndjson
{"id":"abc-123","date":"2024-01-15","amount":-50000,"payee_name":"Grocery Store"}
{"id":"def-456","date":"2024-01-16","amount":-12000,"payee_name":"Coffee Shop"}

# Pipe through jq for filtering:
$ nab transaction list -o ndjson | jq 'select(.amount < -10000)'
```

### Field Selection

Limit output to specific fields (saves context window tokens for agents):

```bash
nab transaction list --fields id,date,amount,payee_name
```

---

## Agent Integration

**nab** is built with AI agents as a first-class user. Here's how to get the most out of it.

### Design Principles

1. **Structured output** — JSON by default, always parseable. NDJSON for streaming.
2. **Schema introspection** — agents discover capabilities at runtime, not from stale docs
3. **Input hardening** — UUIDs, dates, amounts all validated; control chars rejected; path traversal blocked
4. **Dry-run safety** — preview any mutation before executing
5. **Explicit confirmation** — destructive operations require `--yes` to skip prompts
6. **Context discipline** — `--fields` limits response size
7. **Delta efficiency** — `--since-last` uses YNAB's `server_knowledge` for incremental polling

### Agent Skills

nab ships with [SKILL.md](https://github.com/openclaw/skill-spec) files in the `skills/` directory:

| Skill | Description |
|-------|-------------|
| `nab-budgets` | Budget listing and details |
| `nab-accounts` | Account management |
| `nab-categories` | Category and budget assignment |
| `nab-transactions` | Full transaction CRUD |
| `nab-workflow-spending-review` | Spending analysis workflow |
| `nab-workflow-budget-setup` | Monthly budget setup workflow |

The root `skills/AGENTS.md` provides the agent context — rules, conventions, and quick reference.

### Using with Agent Frameworks

**Claude Code / Shelley:**
```bash
# Skills are auto-discovered from the skills/ directory
# Or reference them in your AGENTS.md:
# "For YNAB operations, read skills/AGENTS.md in the nab project"
```

**Gemini CLI:**
```bash
# Install skills
gemini skills install ./skills/nab-transactions.md
```

**Any agent** — just include the skills/ directory contents in your agent's context.

### Example Agent Workflow

```bash
# 1. Discover available budgets
nab budget list --fields id,name

# 2. Check schema to understand transaction structure
nab schema transaction

# 3. Get recent spending
nab transaction list --since 2024-06-01 --fields date,amount,payee_name,category_name

# 4. Preview a new transaction (dry-run)
nab transaction create --dry-run --json '{
  "account_id": "abc-123",
  "date": "2024-06-15",
  "amount": -25000,
  "payee_name": "Coffee Shop"
}'

# 5. Execute it
nab transaction create --json '{...}' --yes
```

---

## Safety Features

### Dry-Run

Preview any mutation without touching the API:

```bash
$ nab transaction create --dry-run --json '{"account_id":"abc","date":"2024-01-15","amount":-50000}'
dry-run: POST transaction create
payload:
{
  "account_id": "abc",
  "date": "2024-01-15",
  "amount": -50000
}
```

### Input Validation

All inputs are validated assuming potentially adversarial data (LLM hallucinations):

- **UUIDs** — must be valid format
- **Dates** — must match `YYYY-MM-DD`
- **Amounts** — must be valid numbers within sane ranges
- **Control characters** — rejected (chars below ASCII 0x20)
- **Path traversal** — `..` blocked in all inputs
- **Query injection** — `?`, `#`, `%` rejected in ID fields
- **Length limits** — memo ≤ 500 chars, payee name ≤ 200 chars

### Confirmation Prompts

Destructive operations require confirmation:

```bash
$ nab transaction delete abc-123
Delete transaction abc-123? [y/N]: y
```

Skip with `--yes` for scripting/agents.

---

## Currency & Amounts

The YNAB API uses **milliunits** internally (1/1000 of a currency unit), but nab
uses a simple, unambiguous convention:

### Input Convention

| Path | Format | Example | Meaning |
|------|--------|---------|---------|
| **Flags** (`--amount`) | Always currency | `--amount 50` | $50.00 |
| **Flags** (`--amount`) | Always currency | `--amount -25.12` | -$25.12 |
| **JSON** (`--json`) | Always milliunits | `"amount": -25120` | -$25.12 |

**The rule is absolute:** convenience flags speak dollars, `--json` speaks milliunits.
No heuristics, no `--milliunits` flag, nothing to remember.

```bash
# These all mean "spend $50":
nab transaction create --amount -50 ...       # -$50.00
nab transaction create --amount -50.00 ...    # -$50.00
nab transaction create --amount "-$50" ...    # -$50.00

# Via JSON, use milliunits (the API's native format):
nab transaction create --json '{"amount": -50000, ...}'
```

### Output

| Format | Amounts shown as |
|--------|------------------|
| JSON | Milliunits (raw API values) |
| Table | Formatted currency (`$50.00`) |
| CSV | Milliunits |

---

## Configuration

### Config File

Stored at `~/.config/nab/config.toml`:

```toml
access_token = "your-token-here"
default_budget = "last-used"
default_output = "json"
```

### Environment Variables

| Variable | Description | Priority |
|----------|-------------|----------|
| `YNAB_ACCESS_TOKEN` | Personal access token | Highest (overrides config) |
| `NAB_BUDGET` | Default budget ID | Via viper |
| `NAB_OUTPUT` | Default output format | Via viper |

### Precedence

1. Command-line flags (highest)
2. Environment variables
3. Config file
4. Defaults

---

## Development

### Prerequisites

- Go 1.23+
- A YNAB Personal Access Token (for integration testing)

### Build & Test

```bash
git clone https://github.com/gtg922r/nab.git
cd nab
go build -o nab .
go test -race ./...
```

### Project Structure

```
nab/
├── cmd/                    # Cobra command definitions
│   ├── root.go             # Root command, global flags
│   ├── helpers.go          # Shared command helpers
│   ├── auth.go             # auth setup, status
│   ├── budget.go           # budget commands
│   ├── account.go          # account commands
│   ├── category.go         # category commands
│   ├── transaction.go      # transaction CRUD
│   ├── payee.go            # payee commands
│   ├── month.go            # month commands
│   ├── scheduled.go        # scheduled transaction CRUD
│   ├── schema.go           # schema introspection
│   └── config_cmd.go       # config management
├── internal/
│   ├── api/                # YNAB API client
│   │   ├── client.go       # HTTP client, auth, rate limiting
│   │   ├── models.go       # All API data types
│   │   ├── budgets.go      # Budget endpoints
│   │   ├── accounts.go     # Account endpoints
│   │   ├── categories.go   # Category endpoints
│   │   ├── transactions.go # Transaction endpoints
│   │   ├── payees.go       # Payee endpoints
│   │   ├── months.go       # Month endpoints
│   │   └── scheduled.go    # Scheduled transaction endpoints
│   ├── config/             # Configuration management
│   ├── output/             # JSON/Table/CSV formatting
│   ├── validate/           # Input validation & hardening
│   └── schema/             # Schema introspection registry
├── skills/                 # Agent skill files (SKILL.md)
├── .github/workflows/      # CI/CD
├── .goreleaser.yml         # Release configuration
├── main.go                 # Entry point
└── go.mod
```

### Adding a New Command

1. Create `cmd/<resource>.go`
2. Define cobra commands with `Use`, `Short`, `Long`, `Example`, `RunE`
3. Use `newClient(cmd)` to get an API client
4. Use `outputResult(cmd, data)` to format output
5. Use `validate` package for input validation
6. Support `--dry-run` for mutations
7. Register in `init()` with `rootCmd.AddCommand()`

### Releasing

```bash
git tag v0.1.0
git push origin v0.1.0  # triggers GitHub Actions → goreleaser → GitHub Release
```

---

## Contributing

Contributions welcome! Please:

1. Fork the repo
2. Create a feature branch (`git checkout -b feat/my-feature`)
3. Use conventional commits (`feat:`, `fix:`, `docs:`, `test:`, `chore:`)
4. Add tests for new functionality
5. Open a PR

---

## License

[MIT](LICENSE) © 2025 Ryan Cash
