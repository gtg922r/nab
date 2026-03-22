# nab Command Reference

Detailed command reference organized by resource. For safety rules, amount conventions, and global flags, see the main SKILL.md.

---

## Budgets

### `nab budget list`

Returns all budgets accessible with the current access token.

```bash
nab budget list
nab budget list --fields id,name
nab budget list --output table
```

**Key fields:** `id`, `name`, `last_modified_on`, `first_month`, `last_month`, `currency_format`

### `nab budget get`

Returns full budget details including accounts, categories, months, and transactions.

```bash
nab budget get                          # Uses last-used budget
nab budget get <budget-id>
nab budget get --fields id,name,accounts
```

> **Warning:** `budget get` without `--fields` returns the *entire* budget — this can be very large. Always use `--fields` to select only what you need.

### `nab budget settings`

Returns budget settings (currency format, date format).

```bash
nab budget settings                     # Uses last-used budget
nab budget settings <budget-id>
nab budget settings --fields currency_format
```

**Key fields:** `date_format`, `currency_format`

### Budget Examples

```bash
# List budgets as a table
nab budget list --fields id,name --output table

# Check currency format for the active budget
nab budget settings --fields currency_format
```

---

## Accounts

### `nab account list`

```bash
nab account list
nab account list --fields id,name,type,balance,closed
nab account list --output table
```

**Key fields:**

| Field | Type | Notes |
|-------|------|-------|
| `id` | UUID | |
| `name` | string | |
| `type` | string | See account types below |
| `on_budget` | boolean | On-budget accounts affect budget categories; off-budget do not |
| `closed` | boolean | |
| `balance` | integer | Milliunits |
| `cleared_balance` | integer | Milliunits |
| `uncleared_balance` | integer | Milliunits |
| `transfer_payee_id` | UUID | Used for transfer transactions between accounts |
| `direct_import_linked` | boolean | |
| `direct_import_in_error` | boolean | |
| `deleted` | boolean | |
| `last_reconciled_at` | string | ISO timestamp |
| `debt_original_balance` | integer | For debt accounts |

**Account types:** `checking`, `savings`, `cash`, `creditCard`, `lineOfCredit`, `otherAsset`, `otherLiability`, `mortgage`, `autoLoan`, `studentLoan`, `personalLoan`, `medicalDebt`, `otherDebt`

### `nab account get`

```bash
nab account get <account-id>
nab account get <account-id> --fields name,balance,cleared_balance,uncleared_balance
```

### `nab account create`

```bash
nab account create --dry-run --json '{
  "name": "New Savings",
  "type": "savings",
  "balance": 500000
}'
```

**Required create fields:**

| Field | Type | Notes |
|-------|------|-------|
| `name` | string | Account name |
| `type` | string | One of the account types listed above |
| `balance` | integer | Opening balance in milliunits |

### Account Examples

```bash
# View all open accounts with balances
nab account list --fields id,name,type,balance --output table

# Find account ID by name
nab account list | jq '.data.accounts[] | select(.name == "Checking") | .id'

# Check for import errors
nab account list | jq '[.data.accounts[] | select(.direct_import_in_error == true)]'

# Get net worth (sum of all open account balances)
nab account list | jq '[.data.accounts[] | select(.closed == false) | .balance] | add'

# Create a new account (dry-run first)
nab account create --dry-run --json '{"name": "Emergency Fund", "type": "savings", "balance": 0}'
```

### Account Tips

- Account IDs are needed when creating transactions.
- Credit card balances are typically negative (they represent debt).
- `transfer_payee_id` is what YNAB uses to link transfer transactions between accounts.
- Balances are in milliunits: `$2,500.00` = `2500000`.

---

## Categories

### `nab category list`

Response is an array of category groups, each containing a `categories` array.

```bash
nab category list
nab category list --fields id,name,budgeted,activity,balance
nab category list --output table
nab category list --output ndjson
nab category list --since-last      # Delta polling
```

**Key fields:**

| Field | Type | Notes |
|-------|------|-------|
| `id` | UUID | |
| `name` | string | |
| `category_group_id` | UUID | Parent group |
| `category_group_name` | string | Parent group name |
| `budgeted` | integer | Milliunits, current month |
| `activity` | integer | Milliunits, current month |
| `balance` | integer | Milliunits, current month |
| `hidden` | boolean | |
| `deleted` | boolean | |
| `goal_type` | string | `TB`, `TBD`, `MF`, `NEED`, `DEBT` |
| `goal_target` | integer | Milliunits |
| `goal_target_month` | string | For TBD goals |
| `goal_percentage_complete` | integer | |
| `goal_under_funded` | integer | Milliunits needed to meet goal |

**Goal types:** `TB` = Target Balance, `TBD` = Target by Date, `MF` = Monthly Funding, `NEED` = Spending Need, `DEBT` = Debt Payoff

### `nab category get`

```bash
nab category get <category-id>
nab category get <category-id> --fields name,budgeted,activity,balance
```

### `nab category create`

```bash
nab category create --dry-run --json '{
  "name": "Subscriptions",
  "category_group_id": "<group-uuid>"
}'
```

### `nab category update`

```bash
nab category update <category-id> --dry-run --json '{"name": "New Category Name"}'
```

### `nab category budget`

Sets the budgeted amount for a category in a specific month.

```bash
nab category budget <category-id> <month> <amount-in-milliunits> --dry-run
```

- **Month** must be first day of month: `YYYY-MM-DD` (e.g., `2024-02-01`).
- **Amount** is in milliunits.

```bash
nab category budget <id> 2024-02-01 500000 --dry-run
```

### Category Examples

```bash
# View categories with balances as a table
nab category list --fields id,name,budgeted,activity,balance --output table

# Flatten categories from groups
nab category list | jq '.data.category_groups[].categories[]'

# Find overspent categories
nab category list | jq '[.data.category_groups[].categories[] | select(.balance < 0)]'

# Check goal progress
nab category list | jq '[.data.category_groups[].categories[] | select(.goal_type != null) | {name, goal_type, goal_percentage_complete, goal_under_funded}]'
```

### Category Tips

- Categories are nested inside groups. Flatten with: `jq '.data.category_groups[].categories[]'`
- `budgeted`, `activity`, and `balance` fields reflect the **current month**. Use `month get` for historical data.
- Look up `category_group_id` from `category list` before creating a new category.

---

## Transactions

### `nab transaction list`

```bash
nab transaction list
nab transaction list --since 2024-01-01
nab transaction list --type unapproved
nab transaction list --type uncategorized
nab transaction list --account <account-id>
nab transaction list --category <category-id>
nab transaction list --payee <payee-id>
nab transaction list --output ndjson
nab transaction list --since-last        # Delta polling
```

**Filter flags:**

| Flag | Value | Notes |
|------|-------|-------|
| `--since` | `YYYY-MM-DD` | Return transactions on or after this date |
| `--since-last` | (none) | Delta polling — returns only changes since last call |
| `--type` | `uncategorized` or `unapproved` | Filter by status |
| `--account` | UUID | Filter by account |
| `--category` | UUID | Filter by category |
| `--payee` | UUID | Filter by payee |

> `--since` and `--since-last` are mutually exclusive. `--since-last` cannot combine with `--account`, `--category`, or `--payee`.

**Key fields:**

| Field | Type | Notes |
|-------|------|-------|
| `id` | UUID | |
| `date` | string | `YYYY-MM-DD` |
| `amount` | integer | Milliunits. Negative = outflow |
| `memo` | string | Max 500 characters |
| `cleared` | string | `cleared`, `uncleared`, `reconciled` |
| `approved` | boolean | |
| `flag_color` | string | Optional flag |
| `account_id` | UUID | |
| `account_name` | string | |
| `payee_id` | UUID | |
| `payee_name` | string | |
| `category_id` | UUID | |
| `category_name` | string | |
| `transfer_account_id` | UUID | Set when this is a transfer |
| `deleted` | boolean | |
| `subtransactions` | array | Split transaction children |

### `nab transaction get`

```bash
nab transaction get <transaction-id>
```

### `nab transaction create`

**Agent path (--json with milliunits):**

```bash
nab transaction create --dry-run --json '{
  "account_id": "<uuid>",
  "date": "2024-01-15",
  "amount": -50000,
  "payee_name": "Grocery Store",
  "category_id": "<uuid>",
  "memo": "Weekly groceries",
  "cleared": "cleared",
  "approved": true
}'
```

**Human path (convenience flags with currency units):**

```bash
nab transaction create --dry-run \
  --account "Checking" \
  --date 2024-01-15 \
  --amount -50.00 \
  --payee "Grocery Store" \
  --category "Groceries"
```

**Create fields:**

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `account_id` | UUID | Yes | |
| `date` | string | Yes | `YYYY-MM-DD` |
| `amount` | integer | Yes | Milliunits. Negative = outflow |
| `payee_id` | UUID | No | Use existing payee |
| `payee_name` | string | No | Creates payee if new |
| `category_id` | UUID | No | |
| `memo` | string | No | Max 500 characters |
| `cleared` | string | No | `cleared`, `uncleared`, `reconciled` |
| `approved` | boolean | No | |
| `flag_color` | string | No | |
| `import_id` | string | No | For deduplication |
| `subtransactions` | array | No | For split transactions |

### Split Transactions

Include a `subtransactions` array. The sum of subtransaction amounts must equal the parent `amount`.

```bash
nab transaction create --dry-run --json '{
  "account_id": "<uuid>",
  "date": "2024-01-15",
  "amount": -100000,
  "payee_name": "Walmart",
  "subtransactions": [
    {"amount": -60000, "category_id": "<uuid>", "memo": "Groceries"},
    {"amount": -40000, "category_id": "<uuid>", "memo": "Household"}
  ]
}'
```

### Bulk Create

Pass an array of transaction objects in `--json`.

### `nab transaction update`

Only include fields you want to change.

```bash
nab transaction update <id> --dry-run --json '{"category_id": "<uuid>", "memo": "Updated"}'
```

### Bulk Update

```bash
nab transaction update --dry-run --json '{
  "transactions": [
    {"id": "<uuid>", "category_id": "<uuid>"},
    {"id": "<uuid>", "category_id": "<uuid>"}
  ]
}'
```

### `nab transaction delete`

```bash
nab transaction delete <id> --dry-run
```

### `nab transaction import`

Imports linked/connected transactions from financial institutions.

```bash
nab transaction import
```

### Delta Polling

```bash
nab transaction list --since-last   # First call fetches all, stores server_knowledge
nab transaction list --since-last   # Subsequent calls return only changes
```

Delta state is stored in `~/.config/nab/delta/`.

### Transaction Examples

```bash
# List recent transactions
nab transaction list --since 2024-01-01 --fields date,payee_name,category_name,amount

# Find unapproved transactions
nab transaction list --type unapproved --fields id,date,payee_name,amount

# Find uncategorized transactions
nab transaction list --type uncategorized --fields id,date,payee_name,amount

# Transactions for a specific account
nab transaction list --account <account-id> --since 2024-01-01

# Look up IDs before creating
nab account list --fields id,name
nab category list --fields id,name
nab transaction create --dry-run --json '{"account_id": "...", "date": "2024-01-15", "amount": -50000, "payee_name": "Store"}'
```

---

## Payees

### `nab payee list`

```bash
nab payee list
nab payee list --fields id,name
nab payee list --output table
```

**Key fields:** `id`, `name`, `transfer_account_id`, `deleted`

### `nab payee get`

```bash
nab payee get <payee-id>
```

### `nab payee update`

Only the `name` field can be updated.

```bash
nab payee update <payee-id> --dry-run --json '{"name": "New Payee Name"}'
```

### Payee Examples

```bash
# Find a payee by name
nab payee list | jq '.data.payees[] | select(.name | test("grocery"; "i"))'

# Rename a payee
nab payee update <payee-id> --dry-run --json '{"name": "Renamed Payee"}'
```

---

## Months

### `nab month list`

```bash
nab month list
nab month list --fields month,income,budgeted,activity,to_be_budgeted
```

**Key fields:** `month`, `income`, `budgeted`, `activity`, `to_be_budgeted`, `age_of_money`, `deleted`

> `to_be_budgeted` is the "Ready to Assign" amount.

### `nab month get`

Returns detailed category-level data for a specific month.

```bash
nab month get <YYYY-MM>
nab month get 2024-01 --fields name,budgeted,activity,balance
```

> Note: Month argument format is `YYYY-MM` (not `YYYY-MM-DD` like `category budget`).

### Month Examples

```bash
# Check Ready to Assign
nab month get 2024-02 --fields to_be_budgeted

# Review spending by category for a month
nab month get 2024-01 --fields name,budgeted,activity,balance --output table

# List all months to see budget history
nab month list --fields month,income,budgeted,activity --output table
```

---

## Scheduled Transactions

### `nab scheduled list`

```bash
nab scheduled list
nab scheduled list --fields id,date_next,frequency,amount,payee_name,category_name
nab scheduled list --output table
```

**Key fields:** `id`, `date_first`, `date_next`, `frequency`, `amount`, `memo`, `flag_color`, `account_id`, `account_name`, `payee_id`, `payee_name`, `category_id`, `category_name`, `transfer_account_id`, `deleted`, `subtransactions`

### `nab scheduled get`

```bash
nab scheduled get <scheduled-transaction-id>
```

### `nab scheduled create`

```bash
nab scheduled create --dry-run --json '{
  "account_id": "<uuid>",
  "date_first": "2024-02-01",
  "frequency": "monthly",
  "amount": -100000,
  "payee_name": "Electric Company",
  "category_id": "<uuid>",
  "memo": "Monthly electric bill"
}'
```

### `nab scheduled update`

```bash
nab scheduled update <id> --dry-run --json '{"amount": -120000}'
```

### `nab scheduled delete`

```bash
nab scheduled delete <id> --dry-run
```

### Scheduled Transaction Examples

```bash
# View upcoming scheduled transactions
nab scheduled list --fields date_next,frequency,payee_name,amount --output table

# Find scheduled transactions for a specific payee
nab scheduled list | jq '[.data.scheduled_transactions[] | select(.payee_name == "Netflix")]'
```
