# nab — Agent Context

## What is nab?

nab is a command-line client for the **YNAB (You Need A Budget) API**. It is designed agent-first, human-friendly: structured JSON output by default, schema introspection, dry-run safety rails, and field filtering to protect your context window.

## Authentication

Set the `YNAB_ACCESS_TOKEN` environment variable **or** run:

```bash
nab auth setup   # interactive — saves token to ~/.config/nab/config.toml
nab auth status  # verify authentication
```

Priority: env var > config file.

## Command Structure

```
nab [global-flags] <resource> <action> [flags]
```

### Global Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--budget` | `-b` | `last-used` | Budget ID or `last-used` |
| `--output` | `-o` | `json` | Output format: `json`, `table`, `csv` |
| `--fields` | | | Comma-separated fields to include |
| `--dry-run` | | `false` | Preview mutating operations |
| `--yes` | `-y` | `false` | Skip confirmation prompts |
| `--quiet` | `-q` | `false` | Suppress non-essential output |
| `--verbose` | `-v` | `false` | Verbose/debug output |
| `--no-color` | | `false` | Disable colored output |
| `--config` | | | Config file path |

### Output

- **JSON** (default): machine-readable, raw API values (milliunits)
- **Table** (`--output table`): human-readable, formatted currency
- **CSV** (`--output csv`): spreadsheet-friendly, raw values

## CRITICAL RULES FOR AGENTS

> **These rules are non-negotiable. Violating them risks data loss or budget corruption.**

1. **Always use `--dry-run` before mutating operations.** Run the command with `--dry-run` first, show the user what will happen, then execute without it.
2. **Always confirm with the user before executing write/delete commands.** Never auto-execute creates, updates, or deletes.
3. **Use `--fields` to limit output and protect context window.** Large budgets can return megabytes of JSON. Select only the fields you need.
4. **Amount convention:** Convenience flags (`--amount`) always use currency units: `--amount 50` means $50.00. The `--json` flag always uses milliunits (the API's native format): `"amount": 50000`. Outflows are negative.
5. **Use `--budget last-used` unless the user specifies a budget.** This is the default and almost always correct.
6. **Use `--json` for create/update operations with full API payloads.** This is the agent path. Convenience flags (name-based resolution) are the human path.
7. **Prefer `nab schema <resource>` over memorizing schemas.** Schemas may change; always introspect first if unsure.
8. **Dates must be `YYYY-MM-DD`.** No other date format is accepted.
9. **All IDs are UUIDs.** Validate before passing to commands.
10. **Never fabricate IDs.** Always look up real IDs from list commands first.

## Quick Reference — All Commands

### Auth
```bash
nab auth setup       # Configure access token
nab auth status      # Show authentication status
```

### Budgets
```bash
nab budget list                    # List all budgets
nab budget get [id]                # Get budget details
nab budget settings [id]           # Get budget settings
```

### Accounts
```bash
nab account list                   # List accounts
nab account get <id>               # Get account details
nab account create --json '{...}'  # Create account
```

### Categories
```bash
nab category list                              # List categories (grouped)
nab category get <id>                          # Get category details
nab category create --json '{...}'             # Create category
nab category update <id> --json '{...}'        # Update category
nab category budget <id> <month> <amount>      # Set budgeted amount
```

### Transactions
```bash
nab transaction list [--since DATE] [--type TYPE] [--account ID] [--category ID] [--payee ID]
nab transaction get <id>                       # Get transaction
nab transaction create --json '{...}'          # Create transaction(s)
nab transaction update <id> --json '{...}'     # Update transaction
nab transaction delete <id>                    # Delete transaction
nab transaction import                         # Trigger linked account import
```

### Payees
```bash
nab payee list                     # List payees
nab payee get <id>                 # Get payee details
nab payee update <id> --json '{...}'  # Update payee name
```

### Months
```bash
nab month list                     # List budget months
nab month get <month>              # Get month detail (with categories)
```

### Scheduled Transactions
```bash
nab scheduled list                     # List scheduled transactions
nab scheduled get <id>                 # Get scheduled transaction
nab scheduled create --json '{...}'    # Create scheduled transaction
nab scheduled update <id> --json '{...}'  # Update scheduled transaction
nab scheduled delete <id>              # Delete scheduled transaction
```

### Schema Introspection
```bash
nab schema list                    # List available schemas
nab schema <resource>              # Dump schema for a resource
```

### Configuration
```bash
nab config show                    # Show current configuration
nab config set <key> <value>       # Set config value
```

## Common Workflows

### 1. Check Budget Overview
```bash
nab budget list --fields id,name
nab account list --fields name,balance,type --output table
```

### 2. Create a Transaction
```bash
# Step 1: Look up IDs
nab account list --fields id,name
nab category list --fields id,name

# Step 2: Dry-run
nab transaction create --dry-run --json '{
  "account_id": "<uuid>",
  "date": "2024-01-15",
  "amount": -50000,
  "payee_name": "Grocery Store",
  "category_id": "<uuid>",
  "memo": "Weekly groceries"
}'

# Step 3: Execute (after user confirms)
nab transaction create --json '{...}'
```

### 3. Review Spending for a Period
```bash
nab transaction list --since 2024-01-01 --fields date,payee_name,category_name,amount
nab month get 2024-01 --fields name,budgeted,activity,balance
```

### 4. Adjust Category Budget
```bash
# Dry-run first
nab category budget <category-id> 2024-02 150000 --dry-run
# Then execute
nab category budget <category-id> 2024-02 150000
```

### 5. Introspect Before Acting
```bash
nab schema transaction   # See all fields, endpoints, examples
nab schema category      # Check what fields are available
```

## Amount Conversion Cheat Sheet

| Dollars | Milliunits | Notes |
|---------|-----------|-------|
| $1.00 | 1000 | |
| $50.00 | 50000 | |
| -$25.50 | -25500 | Outflow |
| $1,000.00 | 1000000 | |
| $0.01 | 10 | Minimum amount |

## Error Handling

nab returns structured errors:
```json
{"error": {"code": "404.2", "type": "resource_not_found", "message": "...", "hint": "..."}}
```

Exit codes: 0=success, 1=general error, 2=auth error, 3=validation error, 4=API error, 5=not found.

## Related Skills

- [nab-budgets](nab-budgets.md) — Budget operations
- [nab-accounts](nab-accounts.md) — Account management
- [nab-categories](nab-categories.md) — Category and budgeting
- [nab-transactions](nab-transactions.md) — Transaction management
- [nab-workflow-spending-review](nab-workflow-spending-review.md) — Spending analysis
- [nab-workflow-budget-setup](nab-workflow-budget-setup.md) — Budget setup
