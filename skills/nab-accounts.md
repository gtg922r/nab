---
name: nab-accounts
version: 0.1.0
description: Manage YNAB accounts - list, view details, create
metadata:
  openclaw:
    requires:
      bins: ["nab"]
---

# nab-accounts

Manage YNAB budget accounts. Accounts represent bank accounts, credit cards, and other financial accounts tracked in a budget.

## Commands

### List Accounts

```bash
nab account list
nab account list --fields id,name,type,balance,closed
nab account list --output table
```

#### Key Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID | Account ID |
| `name` | string | Account name |
| `type` | string | Account type (see below) |
| `on_budget` | boolean | Whether the account is on-budget |
| `closed` | boolean | Whether the account is closed |
| `balance` | integer | Current balance in milliunits |
| `cleared_balance` | integer | Cleared balance in milliunits |
| `uncleared_balance` | integer | Uncleared balance in milliunits |
| `transfer_payee_id` | UUID | Payee ID used for transfers to this account |
| `direct_import_linked` | boolean | Whether account is linked for direct import |
| `direct_import_in_error` | boolean | Whether direct import has an error |
| `deleted` | boolean | Whether account is deleted |
| `last_reconciled_at` | string | Timestamp of last reconciliation |
| `debt_original_balance` | integer | Original balance for debt accounts (milliunits) |

#### Account Types

| Type | Description |
|------|-------------|
| `checking` | Checking account |
| `savings` | Savings account |
| `cash` | Cash account |
| `creditCard` | Credit card |
| `lineOfCredit` | Line of credit |
| `otherAsset` | Other asset account |
| `otherLiability` | Other liability |
| `mortgage` | Mortgage |
| `autoLoan` | Auto loan |
| `studentLoan` | Student loan |
| `personalLoan` | Personal loan |
| `medicalDebt` | Medical debt |
| `otherDebt` | Other debt |

### Get Account Details

```bash
nab account get <account-id>
nab account get <account-id> --fields name,balance,cleared_balance,uncleared_balance
```

### Create Account

```bash
nab account create --dry-run --json '{
  "name": "New Savings",
  "type": "savings",
  "balance": 500000
}'
```

#### Create Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | **yes** | Account name |
| `type` | string | **yes** | Account type (see types above) |
| `balance` | integer | **yes** | Starting balance in milliunits |

## Examples

### View All Accounts with Balances

```bash
nab account list --fields name,type,balance,on_budget --output table
```

Output:
```
NAME             TYPE          BALANCE      ON BUDGET
Checking         checking      $2,500.00    yes
Savings          savings       $10,000.00   yes
Credit Card      creditCard    -$450.00     yes
Mortgage         mortgage      -$250,000    no
```

### Find Account ID by Name

```bash
nab account list --fields id,name | jq '.data.accounts[] | select(.name == "Checking") | .id'
```

### Check for Import Errors

```bash
nab account list --fields name,direct_import_linked,direct_import_in_error | jq '.data.accounts[] | select(.direct_import_in_error == true)'
```

### Get Net Worth Summary

```bash
# All account balances
nab account list --fields name,type,balance,on_budget --output table

# Sum with jq
nab account list | jq '[.data.accounts[] | select(.closed == false) | .balance] | add'
```

### Create a New Account

```bash
# Dry-run first
nab account create --dry-run --json '{
  "name": "Emergency Fund",
  "type": "savings",
  "balance": 0
}'

# Execute after confirmation
nab account create --json '{
  "name": "Emergency Fund",
  "type": "savings",
  "balance": 0
}'
```

## Agent Tips

- **Account IDs are needed for creating transactions.** Always look up the account ID first with `account list --fields id,name`.
- Credit card balances are typically **negative** (they represent debt).
- `on_budget` accounts affect your budget categories. Tracking (off-budget) accounts do not.
- The `transfer_payee_id` is used when creating transfer transactions between accounts.
- Closed and deleted accounts are included in list responses. Filter: `select(.closed == false and .deleted == false)`.
- Balances are in **milliunits**. $2,500.00 = 2500000.
