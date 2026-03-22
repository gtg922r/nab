# nab CLI — Schemas & Type Reference

## Amount Conversion (Milliunits)

All monetary amounts in the API use **milliunits** (1/1000 of a dollar).

**Formula:** `milliunits = dollars × 1000`

| Dollars | Milliunits |
| ----------- | ---------- |
| $0.01 | 10 |
| $1.00 | 1000 |
| $25.50 | 25500 |
| -$25.50 | -25500 |
| $50.00 | 50000 |
| $1,000.00 | 1000000 |

---

## Account Fields & Types

### Account Object Fields

| Field | Type | Description |
| ------------------------- | ------- | ----------------------------------------- |
| id | UUID | Unique identifier |
| name | string | Account name |
| type | string | Account type (see enum below) |
| on_budget | boolean | Whether the account is on-budget |
| closed | boolean | Whether the account is closed |
| balance | integer | Current balance in milliunits |
| cleared_balance | integer | Cleared balance in milliunits |
| uncleared_balance | integer | Uncleared balance in milliunits |
| transfer_payee_id | UUID | Payee ID used for transfers to this account |
| direct_import_linked | boolean | Whether direct import is linked |
| direct_import_in_error | boolean | Whether direct import has an error |
| deleted | boolean | Whether the account is deleted |
| last_reconciled_at | string | ISO 8601 timestamp of last reconciliation |
| debt_original_balance | integer | Original balance for debt accounts, milliunits |

### Account Types

| Value | Description |
| ---------------- | ------------------- |
| checking | Checking account |
| savings | Savings account |
| cash | Cash |
| creditCard | Credit card |
| lineOfCredit | Line of credit |
| otherAsset | Other asset |
| otherLiability | Other liability |
| mortgage | Mortgage |
| autoLoan | Auto loan |
| studentLoan | Student loan |
| personalLoan | Personal loan |
| medicalDebt | Medical debt |
| otherDebt | Other debt |

### Account Create Payload

| Field | Type | Required | Description |
| ------- | ------- | -------- | ----------------------------- |
| name | string | yes | Account name |
| type | string | yes | One of the account types above |
| balance | integer | yes | Opening balance in milliunits |

---

## Category Fields & Types

### Category Object Fields

| Field | Type | Description |
| ------------------------- | ------- | -------------------------------------------- |
| id | UUID | Unique identifier |
| name | string | Category name |
| category_group_id | UUID | Parent category group ID |
| category_group_name | string | Parent category group name |
| budgeted | integer | Amount budgeted this month, milliunits |
| activity | integer | Spending activity this month, milliunits |
| balance | integer | Available balance, milliunits |
| hidden | boolean | Whether the category is hidden |
| deleted | boolean | Whether the category is deleted |
| goal_type | string | Goal type (see enum below) |
| goal_target | integer | Goal target amount, milliunits |
| goal_target_month | string | Target month for goal (YYYY-MM-DD) |
| goal_percentage_complete | integer | Percentage of goal completed |
| goal_under_funded | integer | Amount still needed for goal, milliunits |

### Goal Types

| Value | Description |
| ----- | ---------------------------------------- |
| TB | Target Category Balance |
| TBD | Target Category Balance by Date |
| MF | Monthly Funding |
| NEED | Plan Your Spending |
| DEBT | Debt Payoff |

### Category Create Payload

| Field | Type | Required | Description |
| ----------------- | ------ | -------- | ------------------------- |
| name | string | yes | Category name |
| category_group_id | UUID | yes | Parent category group ID |

---

## Transaction Fields & Types

### Transaction Object Fields

| Field | Type | Description |
| -------------------- | ------- | -------------------------------------------- |
| id | UUID | Unique identifier |
| date | string | Transaction date (YYYY-MM-DD) |
| amount | integer | Amount in milliunits |
| memo | string | Memo text |
| cleared | string | Cleared status (see enum below) |
| approved | boolean | Whether the transaction is approved |
| flag_color | string | Flag color (see enum below) |
| account_id | UUID | Account ID |
| account_name | string | Account name |
| payee_id | UUID | Payee ID |
| payee_name | string | Payee name |
| category_id | UUID | Category ID |
| category_name | string | Category name |
| transfer_account_id | UUID | For transfers, the other account's ID |
| deleted | boolean | Whether the transaction is deleted |
| subtransactions | array | Split transaction sub-items |

### Transaction Create Payload

| Field | Type | Required | Description |
| --------------- | ------- | -------- | ------------------------------------------------- |
| account_id | UUID | yes | Account to create transaction in |
| date | string | yes | Date in YYYY-MM-DD format |
| amount | integer | yes | Amount in milliunits |
| payee_id | UUID | no | Existing payee ID |
| payee_name | string | no | Payee name (creates new payee if no match found) |
| category_id | UUID | no | Category ID |
| memo | string | no | Memo text (max 500 characters) |
| cleared | string | no | cleared, uncleared, or reconciled |
| approved | boolean | no | Whether to auto-approve |
| flag_color | string | no | red, orange, yellow, green, blue, or purple |
| import_id | string | no | Idempotency key (prevents duplicate imports) |
| subtransactions | array | no | Array of subtransaction objects for splits |

### Subtransaction Fields

| Field | Type | Required | Description |
| ----------- | ------- | -------- | ----------------------------- |
| amount | integer | yes | Amount in milliunits |
| category_id | UUID | no | Category ID |
| memo | string | no | Memo text |
| payee_id | UUID | no | Payee ID |

---

## Month Fields

Returned by `nab month get`:

| Field | Type | Description |
| --------------- | ------- | ------------------------------------------------- |
| month | string | Month date (YYYY-MM-DD, first of month) |
| to_be_budgeted | integer | Ready to Assign amount, milliunits |
| income | integer | Total income for the month, milliunits |
| budgeted | integer | Total budgeted for the month, milliunits |
| activity | integer | Total activity for the month, milliunits |
| categories | array | Per-category detail (uses category fields above) |

---

## Cleared Status Values

| Value | Description |
| ------------ | --------------------------------- |
| cleared | Transaction has cleared the bank |
| uncleared | Transaction has not yet cleared |
| reconciled | Transaction has been reconciled |

## Flag Colors

| Value |
| -------- |
| red |
| orange |
| yellow |
| green |
| blue |
| purple |

---

## Error Handling

### Error Response Structure

```json
{
  "error": {
    "code": "...",
    "type": "...",
    "message": "...",
    "hint": "..."
  }
}
```

### Exit Codes

| Code | Meaning |
| ---- | -------------------------------------------- |
| 0 | Success |
| 1 | General error |
| 2 | Authentication error |
| 3 | Validation error |
| 4 | API error (rate limit, server error) |
| 5 | Not found |
