---
name: nab-categories
version: 0.1.0
description: Manage YNAB categories - list, update budgets, view goals
metadata:
  openclaw:
    requires:
      bins: ["nab"]
---

# nab-categories

Manage YNAB budget categories. Categories are organized in groups and control how money is allocated.

## Commands

### List Categories

Returns all categories organized by category group.

```bash
nab category list
nab category list --fields id,name,budgeted,activity,balance
nab category list --output table
nab category list --output ndjson   # one JSON object per line
nab category list --since-last      # delta: only changes since last call
```

The response is structured as an array of **category groups**, each containing an array of **categories**.

#### Key Category Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID | Category ID |
| `name` | string | Category name |
| `category_group_id` | UUID | Parent group ID |
| `category_group_name` | string | Parent group name |
| `budgeted` | integer | Budgeted amount in milliunits for current month |
| `activity` | integer | Spending activity in milliunits (negative = spending) |
| `balance` | integer | Available balance in milliunits |
| `hidden` | boolean | Whether category is hidden |
| `deleted` | boolean | Whether category is deleted |
| `goal_type` | string | Goal type: `TB` (target balance), `TBD` (target by date), `MF` (monthly funding), `NEED` (spending need), `DEBT` (debt payoff) |
| `goal_target` | integer | Goal target amount in milliunits |
| `goal_target_month` | string | Target month for goal (YYYY-MM-DD) |
| `goal_percentage_complete` | integer | Percentage of goal completed |
| `goal_under_funded` | integer | Amount still needed for goal in milliunits |

### Get Category

```bash
nab category get <category-id>
nab category get <category-id> --fields name,budgeted,activity,balance
```

### Create Category

```bash
nab category create --dry-run --json '{
  "name": "Subscriptions",
  "category_group_id": "<group-uuid>"
}'
```

### Update Category

```bash
nab category update <category-id> --dry-run --json '{
  "name": "New Category Name"
}'
```

### Set Budgeted Amount

Assign a budget amount to a category for a specific month.

```bash
nab category budget <category-id> <month> <amount-in-currency>

# Example: Budget $500 for Groceries in February 2024
nab category budget <category-id> 2024-02-01 500000 --dry-run
nab category budget <category-id> 2024-02-01 500000
```

Arguments:
- `category-id`: UUID of the category
- `month`: First day of the month in YYYY-MM-DD format (e.g., `2024-02-01`)
- `amount`: Budgeted amount in **currency units** (e.g. 500 = $500.00)

## Examples

### View All Categories with Balances

```bash
nab category list --fields name,category_group_name,budgeted,activity,balance --output table
```

Output:
```
GROUP              NAME             BUDGETED    ACTIVITY    BALANCE
Immediate Needs    Groceries        $500.00     -$320.50    $179.50
Immediate Needs    Rent             $1,500.00   -$1,500.00  $0.00
True Expenses      Auto Maintenance $100.00     $0.00       $400.00
```

### Find Overspent Categories

```bash
# List all categories, then filter for negative balances with jq
nab category list | jq '[.data.category_groups[].categories[] | select(.balance < 0) | {name, balance}]'
```

### Check Goal Progress

```bash
nab category list --fields name,goal_type,goal_target,goal_percentage_complete,goal_under_funded
```

### Assign Budget for Current Month

```bash
# Step 1: List categories to find ID
nab category list --fields id,name,category_group_name

# Step 2: Dry-run the budget assignment
nab category budget <id> 2024-02-01 300000 --dry-run

# Step 3: Execute after user confirms
nab category budget <id> 2024-02-01 300000
```

### Get Monthly Category Details

Use `nab month get` for a full view of all category budgets for a month:

```bash
nab month get 2024-02 --fields name,budgeted,activity,balance
```

## Agent Tips

- Categories are returned **nested inside category groups**. Flatten with jq if needed: `jq '.data.category_groups[].categories[]'`
- The `budgeted`, `activity`, and `balance` fields are for the **current month** when using `category list`. Use `month get` for historical months.
- When assigning budgets, the month must be the **first day** of the month (e.g., `2024-02-01`, not `2024-02`).
- Goal types: `TB` = Target Category Balance, `TBD` = Target Category Balance by Date, `MF` = Monthly Funding, `NEED` = Plan Your Spending, `DEBT` = Debt Payoff.
- Hidden/deleted categories are included in responses. Filter them: `select(.hidden == false and .deleted == false)`.
- Convenience flag amounts are **always in currency units**. `500` = $500.00. JSON payloads use milliunits.
