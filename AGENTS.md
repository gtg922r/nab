# AGENTS.md — Developer Guide for nab

This file provides context for AI agents and developers working on the nab codebase.

## What is nab?

nab is a Go CLI tool for the YNAB (You Need A Budget) API. It is designed to be agent-first and human-friendly, providing structured JSON output, schema introspection, and safety rails for LLM agents.

## Project Structure

```
nab/
├── main.go                     # Entry point — calls cmd.Execute()
├── cmd/                        # Cobra command definitions
│   ├── root.go                 # Root command, global flags, config init
│   ├── auth.go                 # auth setup, status
│   ├── budget.go               # budget list, get, settings
│   ├── account.go              # account list, get, create
│   ├── category.go             # category list, get, create, update, budget
│   ├── transaction.go          # transaction CRUD
│   ├── payee.go                # payee list, get, update
│   ├── month.go                # month list, get
│   ├── scheduled.go            # scheduled transaction CRUD
│   ├── schema.go               # schema introspection command
│   └── config.go               # config show, set
├── internal/
│   ├── api/                    # YNAB API client
│   │   ├── client.go           # HTTP client, auth, rate limiting
│   │   ├── models.go           # All YNAB API data types
│   │   ├── budgets.go          # Budget API endpoints
│   │   ├── accounts.go         # Account API endpoints
│   │   ├── categories.go       # Category API endpoints
│   │   ├── transactions.go     # Transaction API endpoints
│   │   ├── payees.go           # Payee API endpoints
│   │   ├── months.go           # Month API endpoints
│   │   └── scheduled.go        # Scheduled transaction endpoints
│   ├── config/                 # Configuration management
│   │   ├── config.go
│   │   ├── config_test.go
│   │   ├── delta.go            # Delta/server_knowledge persistence
│   │   └── delta_test.go
│   ├── output/                 # Output formatting
│   │   ├── formatter.go        # JSON/Table/CSV/NDJSON formatters
│   │   ├── fields.go           # Field selection/filtering
│   │   ├── currency.go         # Milliunits <-> currency display
│   │   └── currency_test.go
│   ├── validate/               # Input validation/hardening
│   │   ├── validate.go
│   │   └── validate_test.go
│   └── schema/                 # Schema introspection
│       ├── registry.go         # Schema types and registry
│       ├── schemas.go          # All resource schema definitions
│       └── schema_test.go
├── skills/nab/                 # Agent Skill (agentskills.io format)
│   ├── SKILL.md                # Skill metadata + core instructions
│   └── references/             # Detailed reference docs (loaded on demand)
│       ├── commands.md         # Full command reference by resource
│       ├── workflows.md        # Spending review & budget setup procedures
│       └── schemas.md          # Field schemas, types, error codes
├── go.mod
├── go.sum
├── AGENTS.md                   # This file (developer guide)
└── _DESIGN_SPEC.md             # Product design specification
```

## Building and Testing

```bash
# Build
go build -o nab .

# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/schema/...
go test ./internal/output/...

# Run with verbose output
go test -v ./...

# Build with version info
go build -ldflags "-X github.com/gtg922r/nab/cmd.version=0.1.0" -o nab .
```

## Code Conventions

### Go Idioms

- **Error handling**: Return errors; don’t panic. Use `fmt.Errorf("context: %w", err)` for wrapping.
- **Naming**: Follow standard Go naming (camelCase for unexported, PascalCase for exported).
- **Packages**: Keep packages focused. `internal/` prevents external import.
- **Comments**: All exported types and functions must have doc comments.

### Error Handling Pattern

Commands use structured errors that render differently based on output format:

```go
// In commands:
if err != nil {
    return fmt.Errorf("failed to list transactions: %w", err)
}

// API client returns typed errors:
type APIError struct {
    Code    string `json:"code"`
    Type    string `json:"type"`
    Message string `json:"message"`
    Hint    string `json:"hint"`
}
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Authentication error |
| 3 | Validation error (bad input) |
| 4 | API error (rate limit, server error) |
| 5 | Not found |

### Command Structure Pattern

Every resource command follows this pattern:

```go
// In cmd/<resource>.go

var resourceCmd = &cobra.Command{
    Use:   "resource",
    Short: "Manage resources",
}

var resourceListCmd = &cobra.Command{
    Use:   "list",
    Short: "List all resources",
    RunE:  runResourceList,
}

func init() {
    rootCmd.AddCommand(resourceCmd)
    resourceCmd.AddCommand(resourceListCmd)
    // Add flags specific to this command
}

func runResourceList(cmd *cobra.Command, args []string) error {
    // 1. Get config/flags
    // 2. Validate input
    // 3. Call API client
    // 4. Format and output
    return nil
}
```

### API Client Pattern

```go
// internal/api/client.go - central HTTP client
type Client struct {
    httpClient  *http.Client
    baseURL     string
    accessToken string
}

// Each resource file adds methods to Client:
// internal/api/budgets.go
func (c *Client) ListBudgets() (*BudgetListResponse, error) { ... }
func (c *Client) GetBudget(id string) (*BudgetDetailResponse, error) { ... }
```

### Output Formatting Pattern

```go
// Commands use the formatter:
import "github.com/gtg922r/nab/internal/output"

func runResourceList(cmd *cobra.Command, args []string) error {
    // ... get data ...
    format, _ := cmd.Flags().GetString("output")
    fields, _ := cmd.Flags().GetString("fields")
    return output.Print(data, format, fields)
}
```

## How to Add a New Resource Command

1. **Define API types** in `internal/api/models.go`
2. **Add API methods** in `internal/api/<resource>.go`
3. **Create command file** at `cmd/<resource>.go` following the pattern above
4. **Add schema** in `internal/schema/schemas.go` with `register<Resource>Schema()`
5. **Add tests** for API client and command
6. **Update skills** in `skills/` if user-facing behavior changes

## Engineering Principles

These principles guide decisions about what to build, what to skip, and how to evaluate proposed changes.

1. **Solve proven problems, not theoretical ones.** Don't build for hypothetical users or speculative future needs. If nobody has complained, it's not a problem yet. "Drift" that hasn't caused a bug isn't drift — it's stability. (Example: we keep viper despite 100+ transitive deps because it works and nobody has hit a real issue.)

2. **Every feature is surface area maintained forever.** A new command, flag, or output format is a permanent commitment. The cost isn't writing it — it's testing, documenting, and not breaking it across every future change. Ask: "would I mass-update tests for this in a refactor?" If yes, it better be earning its keep.

3. **Agent-first identity is non-negotiable.** JSON default output is a load-bearing decision, not a preference. Never add context-dependent behavior (like TTY auto-detection switching to table output) that makes the tool behave differently when piped vs. interactive. Agents must be able to rely on deterministic defaults.

4. **Finish contracts before starting new ones.** If the API already returns `server_knowledge` and our client already parses it, persisting it is completing work-in-progress — not adding scope. Prioritize closing gaps in existing features over adding new surface area.

5. **Below-threshold cost changes are just worth doing.** If something is ~15 lines and genuinely useful, the "a workaround exists" argument doesn't hold. The threshold exists because code review, testing, and documentation have fixed overhead — but tiny additions fall below it.

6. **Process should match project scale.** A solo-maintainer v0.x project doesn't need a CHANGELOG, integration test suite, or release automation pipeline. Use GitHub releases. Use `git log`. Add process when the pain of not having it is concrete.

7. **Don't confuse aesthetics with elegance.** Elegance is genuine simplicity — fewer states, fewer branches, fewer ways to misuse an API. It compounds and is always worth pursuing. Aesthetics is surface-level preference — reshuffling deps because the count looks high, rewriting a module because the style feels dated. Don't rewrite functioning systems for aesthetics. Refactor toward elegance when it makes code easier to understand, extend, or maintain — not when it merely looks cleaner.

## Key Design Decisions

- **JSON output by default**: Agents consume JSON; humans opt into `--output table`
- **Milliunits in JSON**: Raw API values in JSON/CSV/NDJSON; formatted currency in table output only
- **NDJSON output**: `--output ndjson` emits one JSON record per line (no envelope), ideal for streaming through jq or line-oriented processing.
- **Delta persistence**: `--since-last` on transaction/category/scheduled list commands uses stored `server_knowledge` for efficient polling. State is stored in `~/.config/nab/delta/`.
- **`--dry-run` for all mutations**: Safety rail for agents. Shows what would happen without executing.
- **`--json` flag for payloads**: Agents send raw API payloads; convenience flags resolve names for humans.
- **Schema introspection**: `nab schema <resource>` lets agents self-serve field/endpoint information.
- **`last-used` budget default**: Matches YNAB app behavior; most users have one budget.

## Dependencies

- `github.com/spf13/cobra` — CLI framework
- `github.com/spf13/viper` — Configuration management
- `github.com/stretchr/testify` — Test assertions

## Reference

- [YNAB API Documentation](https://api.ynab.com/)
- [Design Specification](_DESIGN_SPEC.md)
- [Implementation Plan](_IMPLEMENTATION_PLAN.md)
