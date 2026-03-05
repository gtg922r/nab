---
name: nab-transactions
version: 0.1.0
description: Create, read, update, and delete YNAB transactions
metadata:
  openclaw:
    requires:
      bins: ["nab"]
---

# nab-transactions

Full transaction management for YNAB budgets.

## CRITICAL RULES

- **Amount convention:** Convenience flags (`--amount`) use **currency units**: `--amount 50` = $50.00. The `--json` flag uses **milliunits** (API native): `"amount": 50000`. Outflows are **negative**.
- **Dates must be `YYYY-MM-DD`.** No other format is accepted.
- **Always use `--dry-run` before creating, updating, or deleting transactions.**
- **Always confirm with the user before executing mutations.**
- IDs are UUIDs. Look them up; never fabricate them.

## Commands

### List Transactions

```bash
nab transaction list
nab transaction list --since 2024-01-01
nab transaction list --since 2024-01-01 --type unapproved
nab transaction list --account <account-id>
nab transaction list --category <category-id>
nab transaction list --payee <payee-id>
nab transaction list --fields date,payee_name,amount,category_name
nab transaction list --output table
nab transaction list --output ndjson  # one JSON object per line, for piping
nab transaction list --since-last     # delta: only changes since last call
```

#### Filter Flags

| Flag | Description |
|------|-------------|
| `--since` | Only transactions on or after this date (YYYY-MM-DD) |
| `--since-last` | Delta request: use stored server_knowledge (mutually exclusive with `--since`) |
| `--type` | Filter by type: `uncategorized`, `unapproved` |
| `--account` | Filter by account ID |
| `--category` | Filter by category ID |
| `--payee` | Filter by payee ID |

#### Key Fields

`id`, `date`, `amount`, `memo`, `cleared`, `approved`, `flag_color`, `account_id`, `account_name`, `payee_id`, `payee_name`, `category_id`, `category_name`, `transfer_account_id`, `deleted`, `subtransactions`.

### Get Transaction

```bash
nab transaction get <transaction-id>
nab transaction get <transaction-id> --fields date,amount,payee_name,memo
```

### Create Transaction

#### Agent Path (--json)

Use this path when you have IDs already resolved.

```bash
# Single transaction
nab transaction create --dry-run --json '{
  "account_id": "<account-uuid>",
  "date": "2024-01-15",
  "amount": -50000,
  "payee_name": "Grocery Store",
  "category_id": "<category-uuid>",
  "memo": "Weekly groceries",
  "cleared": "cleared",
  "approved": true
}'
```

#### Human Path (Convenience Flags)

Resolves names to IDs automatically.

```bash
nab transaction create --dry-run \
  --account "Checking" \
  --date 2024-01-15 \
  --amount -50.00 \
  --payee "Grocery Store" \
  --category "Groceries" \
  --memo "Weekly groceries"
```

> `--amount` ALWAYS interprets as currency: `--amount 50` = $50.00, `--amount -25.12` = -$25.12. For milliunits, use `--json`.

#### Create Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `account_id` | UUID | **yes** | Account for the transaction |
| `date` | string | **yes** | Date in YYYY-MM-DD |
| `amount` | integer | **yes** | Milliunits (negative = outflow) |
| `payee_id` | UUID | no | Existing payee ID |
| `payee_name` | string | no | Payee name (creates if new) |
| `category_id` | UUID | no | Category ID |
| `memo` | string | no | Memo text (max 500 chars) |
| `cleared` | string | no | `cleared`, `uncleared`, `reconciled` |
| `approved` | boolean | no | Whether the transaction is approved |
| `flag_color` | string | no | `red`, `orange`, `yellow`, `green`, `blue`, `purple` |
| `import_id` | string | no | Idempotency key for imports |
| `subtransactions` | array | no | Split transaction sub-items |

### Split Transactions

To create a split transaction, include `subtransactions`:

```bash
nab transaction create --dry-run --json '{
  "account_id": "<account-uuid>",
  "date": "2024-01-15",
  "amount": -75000,
  "payee_name": "Target",
  "subtransactions": [
    {
      "amount": -50000,
      "category_id": "<groceries-uuid>",
      "memo": "Groceries"
    },
    {
      "amount": -25000,
      "category_id": "<household-uuid>",
      "memo": "Cleaning supplies"
    }
  ]
}'
```

> The sum of subtransaction amounts **must equal** the parent transaction amount.

### Bulk Create

Pass an array of transactions:

```bash
nab transaction create --dry-run --json '[
  {
    "account_id": "<uuid>",
    "date": "2024-01-15",
    "amount": -25000,
    "payee_name": "Coffee Shop"
  },
  {
    "account_id": "<uuid>",
    "date": "2024-01-15",
    "amount": -12000,
    "payee_name": "Parking"
  }
]'
```

### Update Transaction

```bash
nab transaction update <transaction-id> --dry-run --json '{
  "category_id": "<new-category-uuid>",
  "memo": "Updated memo"
}'
```

Only include the fields you want to change.

### Bulk Update

Update multiple transactions at once:

```bash
nab transaction update --dry-run --json '{
  "transactions": [
    {"id": "<uuid-1>", "category_id": "<category-uuid>"},
    {"id": "<uuid-2>", "approved": true}
  ]
}'
```

### Delete Transaction

```bash
nab transaction delete <transaction-id> --dry-run
nab transaction delete <transaction-id>          # after confirmation
```

### Import Linked Transactions

Trigger an import of transactions from linked bank accounts:

```bash
nab transaction import
```

Returns the IDs of any newly imported transactions.

## Common Patterns for Agents

### Delta Polling (Efficient Change Detection)

```bash
# First call fetches everything, stores server_knowledge
nab transaction list --since-last

# Subsequent calls only return changes since last call
nab transaction list --since-last

# Output includes server_knowledge in metadata:
# {"data": [...], "server_knowledge": 1234}

# Stream changes through jq:
nab transaction list --since-last --output ndjson | jq 'select(.amount < 0)'
```

> Delta state is stored per-budget in `~/.config/nab/delta/`. `--since-last` cannot be combined with `--account`, `--category`, or `--payee` filters.

### Look Up IDs Before Creating

```bash
# 1. Get account ID
nab account list --fields id,name

# 2. Get category ID
nab category list --fields id,name

# 3. Create with resolved IDs
nab transaction create --dry-run --json '{...}'
```

### Retrieve Recent Spending

```bash
nab transaction list --since 2024-01-01 --fields date,payee_name,amount,category_name --output table
```

### Find Unapproved Transactions

```bash
nab transaction list --type unapproved --fields id,date,payee_name,amount
```

### Categorize Uncategorized Transactions

```bash
# 1. Find uncategorized
nab transaction list --type uncategorized --fields id,date,payee_name,amount

# 2. Update each with a category
nab transaction update <id> --dry-run --json '{"category_id": "<uuid>"}'
```

## Amount Conversion Reference

| Dollars | Milliunits | Direction |
|---------|-----------|----------|
| $50.00 | 50000 | Inflow |
| -$50.00 | -50000 | Outflow |
| $1,234.56 | 1234560 | Inflow |
| -$0.99 | -990 | Outflow |

Formula: `milliunits = dollars * 1000`
