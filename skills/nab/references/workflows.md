# Workflows

Multi-step procedural guides for common budget tasks.

## Spending Review

Analyze spending over a date range — surface top categories, overspending, and top payees.

### Step 1: Identify the Active Budget

```bash
nab budget list --fields id,name --output table
```

If multiple budgets exist, ask the user which one. Set `--budget <id>` on subsequent commands or rely on last-used.

### Step 2: Understand Account Structure

```bash
nab account list --fields name,type,balance,on_budget --output table
```

Note which accounts are on-budget — off-budget accounts (tracking) won't appear in category spending.

### Step 3: Retrieve Transactions for the Date Range

```bash
nab transaction list --since <YYYY-MM-DD> --fields date,payee_name,category_name,amount,account_name
```

Use `--fields` to keep output concise. For large datasets, pipe through `jq`.

### Step 4: Aggregate Spending by Category

```bash
nab transaction list --since <YYYY-MM-DD> | jq '
  [.data.transactions[] | select(.amount < 0) | {category_name, amount}]
  | group_by(.category_name)
  | map({category: .[0].category_name, total_spent: (map(.amount) | add), count: length})
  | sort_by(.total_spent)'
```

### Step 5: Compare with Budgeted Amounts

Run once per month in the range (month format is `YYYY-MM`):

```bash
nab month get <YYYY-MM> | jq '
  [.data.month.categories[]
   | select(.hidden == false and .deleted == false)
   | {name, budgeted, activity, balance,
      overspent: (if .balance < 0 then true else false end)}]
  | sort_by(.balance)'
```

### Step 6: Identify Overspending

```bash
nab month get <YYYY-MM> | jq '
  [.data.month.categories[]
   | select(.balance < 0 and .hidden == false and .deleted == false)
   | {name, budgeted, activity, balance}]'
```

### Step 7: Top Payees Analysis (Optional)

```bash
nab transaction list --since <YYYY-MM-DD> | jq '
  [.data.transactions[] | select(.amount < 0) | {payee_name, amount}]
  | group_by(.payee_name)
  | map({payee: .[0].payee_name, total_spent: (map(.amount) | add), count: length})
  | sort_by(.total_spent)
  | .[:10]'
```

### Step 8: Summarize Findings

Present to the user:

- Total spending for the period
- Top 5–10 categories by spend
- Overspent categories (negative balance)
- Top 5–10 payees
- Actual vs. budgeted comparison
- Actionable recommendations

For multi-month analysis, iterate steps 5–6 across each month.

---

## Budget Setup

Allocate money to categories for a given month.

### Step 1: Get Category Overview

Detailed view:

```bash
nab month get <YYYY-MM> | jq '
  [.data.month.categories[]
   | select(.hidden == false and .deleted == false)
   | {name, category_group_name, budgeted, activity, balance,
      goal_type, goal_under_funded}]'
```

Human-readable summary:

```bash
nab category list --fields category_group_name,name,budgeted,balance --output table
```

### Step 2: Check Ready to Assign

```bash
nab month get <YYYY-MM> | jq '
  .data.month | {month, to_be_budgeted, income, budgeted, activity}'
```

`to_be_budgeted` is YNAB's "Ready to Assign":

- **Positive** → money available to assign.
- **Zero** → fully allocated.
- **Negative** → over-budgeted; must move money between categories.

### Step 3: Review Goals and Underfunded Categories

```bash
nab month get <YYYY-MM> | jq '
  [.data.month.categories[]
   | select(.goal_under_funded != null and .goal_under_funded > 0
           and .hidden == false)
   | {name, goal_type, goal_target, budgeted, goal_under_funded}]
  | sort_by(-.goal_under_funded)'
```

### Step 4: Assign Amounts to Categories

Dry-run first, then execute after user confirms:

```bash
nab category budget <category-id> <YYYY-MM-01> <amount> --dry-run
nab category budget <category-id> <YYYY-MM-01> <amount>
```

Note: the budget command takes a date in `YYYY-MM-01` format (first of the month).

Priority order for allocation:

1. **Obligations** — rent, utilities, insurance, minimum debt payments
2. **True expenses** — car maintenance, annual subscriptions, irregular bills
3. **Savings goals** — emergency fund, targeted savings
4. **Lifestyle** — groceries, dining, entertainment

### Step 5: Verify Allocations

```bash
nab month get <YYYY-MM> | jq '.data.month.to_be_budgeted'
```

Goal is `0` (every dollar has a job). If non-zero, return to Step 4.

### Step 6: Handle Overspending from Previous Month (Optional)

Check for categories that ended the prior month negative:

```bash
nab month get <YYYY-MM> | jq '
  [.data.month.categories[]
   | select(.balance < 0 and .hidden == false)
   | {name, balance}]'
```

Negative balances roll forward and reduce the current month's Ready to Assign. Cover them by budgeting additional funds to those categories.
