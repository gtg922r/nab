---
name: nab-workflow-budget-setup
version: 0.1.0
description: Set up or adjust a monthly budget using nab CLI
metadata:
  openclaw:
    requires:
      bins: ["nab", "jq"]
      skills: ["nab-categories", "nab-accounts"]
---

# Budget Setup Workflow

A step-by-step workflow for setting up or adjusting a monthly budget.

## Prerequisites

- `nab` CLI authenticated
- `jq` installed for JSON processing
- Budget ID known (or use `last-used`)

## Workflow Steps

### Step 1: Get Current Month’s Category Overview

Retrieve all categories with their current budgeted amounts and balances.

```bash
# Replace YYYY-MM with the target month
nab month get 2024-02 | jq '
  [.data.month.categories[]
    | select(.hidden == false and .deleted == false)
    | {name, category_group_name, budgeted, activity, balance, goal_type, goal_under_funded}]
'
```

For a human-readable view:

```bash
nab category list --fields category_group_name,name,budgeted,balance --output table
```

### Step 2: Check Ready to Assign (Available Income)

The month summary shows how much is available to assign.

```bash
nab month get 2024-02 | jq '.data.month | {month: .month, to_be_budgeted, income, budgeted, activity}'
```

| Field | Description |
|-------|-------------|
| `to_be_budgeted` | Amount available to assign (milliunits) — this is your "Ready to Assign" |
| `income` | Total income for the month |
| `budgeted` | Total already budgeted |
| `activity` | Total spending activity |

> If `to_be_budgeted` is 0 or negative, all funds are already assigned (or overspent). The user may need to move money between categories rather than assign new funds.

### Step 3: Review Goals and Underfunded Categories

Identify categories that need funding based on goals.

```bash
nab month get 2024-02 | jq '
  [.data.month.categories[]
    | select(.goal_under_funded != null and .goal_under_funded > 0 and .hidden == false)
    | {name, goal_type, goal_target, budgeted, goal_under_funded}]
  | sort_by(-.goal_under_funded)
'
```

This shows categories where the goal hasn’t been fully funded yet.

### Step 4: Assign Amounts to Categories

For each category the user wants to budget, use the `category budget` command.

```bash
# Always dry-run first
nab category budget <category-id> 2024-02-01 500000 --dry-run

# Then execute after user confirms
nab category budget <category-id> 2024-02-01 500000
```

> **Important:** The month argument must be the **first day** of the month: `2024-02-01`, not `2024-02`.

#### Common Budget Assignments

```bash
# Rent: $1,500
nab category budget <rent-id> 2024-02-01 1500000 --dry-run

# Groceries: $500
nab category budget <groceries-id> 2024-02-01 500000 --dry-run

# Dining Out: $200
nab category budget <dining-id> 2024-02-01 200000 --dry-run

# Emergency Fund: $300
nab category budget <emergency-id> 2024-02-01 300000 --dry-run
```

### Step 5: Verify Allocations

After making assignments, verify the budget state.

```bash
# Check Ready to Assign is $0 (fully budgeted)
nab month get 2024-02 | jq '.data.month.to_be_budgeted'

# Review all categories
nab month get 2024-02 | jq '
  [.data.month.categories[]
    | select(.hidden == false and .deleted == false and .budgeted > 0)
    | {name, budgeted, balance}]
  | sort_by(-.budgeted)
'
```

The goal is `to_be_budgeted == 0`. If it’s:
- **Positive**: Money still needs to be assigned
- **Negative**: Over-budgeted — need to reduce some categories
- **Zero**: Perfectly allocated ✓

### Step 6: Handle Overspending from Previous Month (Optional)

If categories had negative balances last month, they may need attention.

```bash
nab month get 2024-01 | jq '
  [.data.month.categories[]
    | select(.balance < 0 and .hidden == false)
    | {name, balance}]
'
```

Credit card overspending creates debt; cash overspending borrows from Ready to Assign.

## Quick Budget Template

For agents helping users set up a budget from scratch, here’s a standard approach:

1. **Get total income**: Check `to_be_budgeted` from `month get`
2. **Fund obligations first**: Rent, utilities, insurance, minimum debt payments
3. **Fund true expenses**: Car maintenance, annual subscriptions (monthly amount)
4. **Fund goals**: Emergency fund, savings targets
5. **Fund lifestyle**: Groceries, dining out, entertainment, clothing
6. **Check remaining**: Ensure `to_be_budgeted == 0`

## Multi-Category Batch Script

For setting up many categories at once, collect all the assignments and execute them:

```bash
# Collect category IDs and amounts
nab category list --fields id,name,category_group_name | jq '.data.category_groups[].categories[] | {id, name}'

# Execute assignments (after user reviews and confirms)
nab category budget <id-1> 2024-02-01 1500000  # Rent
nab category budget <id-2> 2024-02-01 500000   # Groceries
nab category budget <id-3> 2024-02-01 200000   # Dining Out
nab category budget <id-4> 2024-02-01 150000   # Transportation
nab category budget <id-5> 2024-02-01 100000   # Entertainment
```

## Agent Tips

- **Always show the user what you plan to assign** before executing any `category budget` commands.
- Present amounts in **dollars**, not milliunits. Convert for display: `$500.00` not `500000`.
- The YNAB philosophy is to "give every dollar a job" — `to_be_budgeted` should reach exactly `0`.
- If the user is over-budget, help them identify which categories to reduce.
- Use `--dry-run` on every budget assignment before executing.
- Category IDs must be looked up fresh — never assume or cache them across sessions.
- Month format for `category budget` is `YYYY-MM-DD` (first of month). Month format for `month get` is `YYYY-MM`.
