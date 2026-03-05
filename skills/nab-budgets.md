---
name: nab-budgets
version: 0.1.0
description: Manage YNAB budgets - list, view details, and settings
metadata:
  openclaw:
    requires:
      bins: ["nab"]
---

# nab-budgets

Manage YNAB budgets using the nab CLI. Budgets are the top-level organizational unit in YNAB.

## Commands

### List Budgets

Returns all budgets accessible with the current access token.

```bash
nab budget list
nab budget list --fields id,name
nab budget list --output table
```

Key fields: `id`, `name`, `last_modified_on`, `first_month`, `last_month`, `currency_format`.

### Get Budget Details

Returns full budget details including accounts, categories, months, and transactions.

```bash
nab budget get                          # Uses last-used budget
nab budget get <budget-id>
nab budget get --fields id,name,accounts
```

> **Agent tip:** `budget get` without `--fields` returns the *entire* budget — this can be very large. Always use `--fields` to select only what you need.

### Get Budget Settings

Returns budget settings (currency format, date format).

```bash
nab budget settings                     # Uses last-used budget
nab budget settings <budget-id>
```

Key fields: `date_format`, `currency_format`.

## Examples

### Find Your Budget ID

```bash
nab budget list --fields id,name --output table
```

Output:
```
ID                                    NAME
12345678-abcd-1234-efgh-123456789012  My Budget
87654321-dcba-4321-hgfe-210987654321  Shared Budget
```

### Check Budget Currency

```bash
nab budget settings --fields currency_format
```

## Agent Tips

- **Start every session** by running `nab budget list --fields id,name` to identify available budgets.
- The `--budget last-used` default corresponds to the most recently modified budget in the YNAB app.
- If the user has multiple budgets, ask which one they want to work with.
- Budget IDs are UUIDs. Never fabricate them.
- `budget get` without field filtering can return the entire budget snapshot — avoid this unless you specifically need everything.
