---
name: nab-workflow-spending-review
version: 0.1.0
description: Analyze spending patterns using nab CLI
metadata:
  openclaw:
    requires:
      bins: ["nab", "jq"]
      skills: ["nab-transactions", "nab-categories"]
---

# Spending Review Workflow

A step-by-step workflow for analyzing spending patterns over a given period.

## Prerequisites

- `nab` CLI authenticated (`YNAB_ACCESS_TOKEN` set or `nab auth setup` completed)
- `jq` installed for JSON processing
- Budget ID known (or use `last-used`)

## Workflow Steps

### Step 1: Identify the Active Budget

```bash
nab budget list --fields id,name --output table
```

If the user has multiple budgets, ask which one to analyze. Set `--budget <id>` on subsequent commands, or rely on `last-used`.

### Step 2: Understand Account Structure

Get an overview of accounts to understand where money flows.

```bash
nab account list --fields name,type,balance,on_budget --output table
```

Note which accounts are on-budget (these affect category spending).

### Step 3: Retrieve Transactions for the Date Range

Pull all transactions for the review period.

```bash
# Example: review January 2024
nab transaction list --since 2024-01-01 --fields date,payee_name,category_name,amount,account_name
```

> **Context window tip:** If the period is long, use `--fields` to limit output. For very large datasets, process with jq pipes rather than loading everything into context.

### Step 4: Aggregate Spending by Category

Use jq to group and sum transactions by category.

```bash
nab transaction list --since 2024-01-01 | jq '
  [.data.transactions[]
    | select(.amount < 0)
    | {category_name, amount}]
  | group_by(.category_name)
  | map({
      category: .[0].category_name,
      total_spent: (map(.amount) | add),
      count: length
    })
  | sort_by(.total_spent)
'
```

This produces a sorted list of categories by total spending (most spending first, since amounts are negative).

### Step 5: Compare with Budgeted Amounts

Get the budgeted amounts for the same month.

```bash
nab month get 2024-01 | jq '
  [.data.month.categories[]
    | select(.hidden == false and .deleted == false)
    | {
        name,
        budgeted,
        activity,
        balance,
        overspent: (if .balance < 0 then true else false end)
      }]
  | sort_by(.balance)
'
```

### Step 6: Identify Overspending

Find categories where spending exceeded the budget.

```bash
nab month get 2024-01 | jq '
  [.data.month.categories[]
    | select(.balance < 0 and .hidden == false and .deleted == false)
    | {name, budgeted, activity, balance}]
'
```

### Step 7: Top Payees Analysis (Optional)

Identify which payees received the most spending.

```bash
nab transaction list --since 2024-01-01 | jq '
  [.data.transactions[]
    | select(.amount < 0)
    | {payee_name, amount}]
  | group_by(.payee_name)
  | map({
      payee: .[0].payee_name,
      total_spent: (map(.amount) | add),
      count: length
    })
  | sort_by(.total_spent)
  | .[:10]
'
```

### Step 8: Summarize Findings

Present the user with:

1. **Total spending** for the period
2. **Top spending categories** (top 5-10)
3. **Overspent categories** and by how much
4. **Top payees** (top 5-10)
5. **Comparison** of actual vs. budgeted for key categories
6. **Recommendations** based on patterns (e.g., "Dining Out was $200 over budget")

## Example Output Summary

```
## January 2024 Spending Review

**Total Spending:** $3,245.67

### Top Categories
| Category        | Budgeted  | Spent     | Remaining |
|-----------------|-----------|-----------|----------|
| Rent            | $1,500.00 | $1,500.00 | $0.00    |
| Groceries       | $500.00   | $520.50   | -$20.50  | ⚠️
| Dining Out      | $200.00   | $345.20   | -$145.20 | ⚠️
| Transportation  | $150.00   | $98.30    | $51.70   |
| Entertainment   | $100.00   | $112.40   | -$12.40  | ⚠️

### Overspent Categories
- **Dining Out**: $145.20 over budget
- **Groceries**: $20.50 over budget
- **Entertainment**: $12.40 over budget

### Recommendations
- Consider increasing the Dining Out budget or finding ways to reduce restaurant spending
- Groceries was only slightly over — might be a one-time variance
```

## Agent Tips

- Remember: all amounts from nab are in **milliunits**. Divide by 1000 for display.
- Activity values are **negative** for spending. Negate them when presenting totals.
- Filter out hidden/deleted categories to avoid confusion.
- For multi-month analysis, iterate over months: `nab month get 2024-01`, `nab month get 2024-02`, etc.
- If the transaction list is very large, consider analyzing month-by-month instead of pulling the entire range.
- Present dollar amounts to the user, never raw milliunits.
