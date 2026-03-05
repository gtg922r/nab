package schema

func registerBudgetSchema() {
	Registry["budget"] = &Schema{
		Name:        "budget",
		Description: "A YNAB budget. Each budget contains accounts, categories, transactions, and other financial data.",
		Fields: []Field{
			{Name: "id", Type: "string", Description: "UUID of the budget", ReadOnly: true},
			{Name: "name", Type: "string", Description: "Name of the budget"},
			{Name: "last_modified_on", Type: "string", Description: "ISO 8601 timestamp of last modification", Nullable: true, ReadOnly: true},
			{Name: "first_month", Type: "string", Description: "First month of the budget (ISO date)", Nullable: true, ReadOnly: true},
			{Name: "last_month", Type: "string", Description: "Last month of the budget (ISO date)", Nullable: true, ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets",
				Description: "List all budgets",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}",
				Description: "Get a single budget by ID",
				Parameters: []Parameter{
					{Name: "budget_id", Type: "string", Required: true, Description: "UUID of the budget or 'last-used'"},
				},
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/settings",
				Description: "Get budget settings",
				Parameters: []Parameter{
					{Name: "budget_id", Type: "string", Required: true, Description: "UUID of the budget or 'last-used'"},
				},
			},
		},
		Examples: []Example{
			{Description: "List all budgets", Command: "nab budget list"},
			{Description: "Get the last-used budget", Command: "nab budget get last-used"},
			{Description: "Get budget settings", Command: "nab budget settings"},
		},
	}
}

func registerAccountSchema() {
	Registry["account"] = &Schema{
		Name:        "account",
		Description: "A financial account within a budget (checking, savings, credit card, etc.).",
		Fields: []Field{
			{Name: "id", Type: "string", Description: "UUID of the account", ReadOnly: true},
			{Name: "name", Type: "string", Description: "Name of the account"},
			{Name: "type", Type: "string", Description: "Account type: checking, savings, creditCard, cash, lineOfCredit, otherAsset, otherLiability, mortgage, autoLoan, studentLoan, personalLoan, medicalDebt, otherDebt"},
			{Name: "on_budget", Type: "bool", Description: "Whether the account is on budget", ReadOnly: true},
			{Name: "closed", Type: "bool", Description: "Whether the account is closed", ReadOnly: true},
			{Name: "note", Type: "string", Description: "Account note", Nullable: true},
			{Name: "balance", Type: "int64", Description: "Current balance in milliunits"},
			{Name: "cleared_balance", Type: "int64", Description: "Cleared balance in milliunits", ReadOnly: true},
			{Name: "uncleared_balance", Type: "int64", Description: "Uncleared balance in milliunits", ReadOnly: true},
			{Name: "transfer_payee_id", Type: "string", Description: "Payee ID for transfers to this account", Nullable: true, ReadOnly: true},
			{Name: "deleted", Type: "bool", Description: "Whether the account has been deleted", ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/accounts",
				Description: "List all accounts for a budget",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/accounts/{account_id}",
				Description: "Get a single account",
				Parameters: []Parameter{
					{Name: "account_id", Type: "string", Required: true, Description: "UUID of the account"},
				},
			},
			{
				Method:      "POST",
				Path:        "/budgets/{budget_id}/accounts",
				Description: "Create a new account",
				Parameters: []Parameter{
					{Name: "name", Type: "string", Required: true, Description: "Account name"},
					{Name: "type", Type: "string", Required: true, Description: "Account type"},
					{Name: "balance", Type: "int64", Required: true, Description: "Starting balance in milliunits"},
				},
			},
		},
		Examples: []Example{
			{Description: "List all accounts", Command: "nab account list"},
			{Description: "Get a single account", Command: "nab account get <id>"},
			{Description: "Create a new checking account", Command: `nab account create --json '{"name":"Checking","type":"checking","balance":0}'`},
		},
	}
}

func registerCategorySchema() {
	Registry["category"] = &Schema{
		Name:        "category",
		Description: "A budget category. Categories are organized into groups and track budgeted, spent, and available amounts.",
		Fields: []Field{
			{Name: "id", Type: "string", Description: "UUID of the category", ReadOnly: true},
			{Name: "category_group_id", Type: "string", Description: "UUID of the parent category group", ReadOnly: true},
			{Name: "category_group_name", Type: "string", Description: "Name of the parent category group", ReadOnly: true},
			{Name: "name", Type: "string", Description: "Name of the category"},
			{Name: "hidden", Type: "bool", Description: "Whether the category is hidden"},
			{Name: "note", Type: "string", Description: "Category note", Nullable: true},
			{Name: "budgeted", Type: "int64", Description: "Amount budgeted in milliunits"},
			{Name: "activity", Type: "int64", Description: "Activity amount in milliunits", ReadOnly: true},
			{Name: "balance", Type: "int64", Description: "Available balance in milliunits", ReadOnly: true},
			{Name: "goal_type", Type: "string", Description: "Goal type (TB, TBD, MF, NEED, DEBT)", Nullable: true},
			{Name: "goal_target", Type: "int64", Description: "Goal target amount in milliunits", Nullable: true},
			{Name: "goal_target_date", Type: "string", Description: "Goal target date (ISO date)", Nullable: true},
			{Name: "goal_percentage_complete", Type: "int64", Description: "Percentage of goal completed", Nullable: true, ReadOnly: true},
			{Name: "deleted", Type: "bool", Description: "Whether the category has been deleted", ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/categories",
				Description: "List all categories grouped by category group",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/categories/{category_id}",
				Description: "Get a single category",
				Parameters: []Parameter{
					{Name: "category_id", Type: "string", Required: true, Description: "UUID of the category"},
				},
			},
			{
				Method:      "POST",
				Path:        "/budgets/{budget_id}/categories",
				Description: "Create a new category",
				Parameters: []Parameter{
					{Name: "name", Type: "string", Required: true, Description: "Category name"},
					{Name: "category_group_id", Type: "string", Required: true, Description: "UUID of the category group"},
				},
			},
			{
				Method:      "PATCH",
				Path:        "/budgets/{budget_id}/categories/{category_id}",
				Description: "Update a category",
				Parameters: []Parameter{
					{Name: "category_id", Type: "string", Required: true, Description: "UUID of the category"},
				},
			},
			{
				Method:      "PATCH",
				Path:        "/budgets/{budget_id}/months/{month}/categories/{category_id}",
				Description: "Update a category for a specific month (e.g. assign budget amount)",
				Parameters: []Parameter{
					{Name: "month", Type: "string", Required: true, Description: "Budget month (ISO date, e.g. 2024-01-01)"},
					{Name: "category_id", Type: "string", Required: true, Description: "UUID of the category"},
					{Name: "budgeted", Type: "int64", Required: true, Description: "Amount to budget in milliunits"},
				},
			},
		},
		Examples: []Example{
			{Description: "List all categories", Command: "nab category list"},
			{Description: "Delta: only changes since last call", Command: "nab category list --since-last"},
			{Description: "Assign $500 to a category for January", Command: `nab category budget <category_id> --month 2024-01-01 --amount 500000`},
		},
	}
}

func registerTransactionSchema() {
	Registry["transaction"] = &Schema{
		Name:        "transaction",
		Description: "A financial transaction. Transactions record money movement in and out of accounts.",
		Fields: []Field{
			{Name: "id", Type: "string", Description: "UUID of the transaction", ReadOnly: true},
			{Name: "date", Type: "string", Description: "Transaction date (ISO date)"},
			{Name: "amount", Type: "int64", Description: "Transaction amount in milliunits (negative for outflow)"},
			{Name: "memo", Type: "string", Description: "Transaction memo", Nullable: true},
			{Name: "cleared", Type: "string", Description: "Cleared status: cleared, uncleared, reconciled"},
			{Name: "approved", Type: "bool", Description: "Whether the transaction is approved"},
			{Name: "flag_color", Type: "string", Description: "Flag color: red, orange, yellow, green, blue, purple", Nullable: true},
			{Name: "flag_name", Type: "string", Description: "Custom flag name", Nullable: true},
			{Name: "account_id", Type: "string", Description: "UUID of the account"},
			{Name: "account_name", Type: "string", Description: "Name of the account", ReadOnly: true},
			{Name: "payee_id", Type: "string", Description: "UUID of the payee", Nullable: true},
			{Name: "payee_name", Type: "string", Description: "Name of the payee", Nullable: true},
			{Name: "category_id", Type: "string", Description: "UUID of the category", Nullable: true},
			{Name: "category_name", Type: "string", Description: "Name of the category", Nullable: true, ReadOnly: true},
			{Name: "transfer_account_id", Type: "string", Description: "UUID of the transfer account", Nullable: true, ReadOnly: true},
			{Name: "import_id", Type: "string", Description: "Import ID for deduplication", Nullable: true},
			{Name: "subtransactions", Type: "[]subtransaction", Description: "Split transaction sub-items", Nullable: true},
			{Name: "deleted", Type: "bool", Description: "Whether the transaction has been deleted", ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/transactions",
				Description: "List transactions for a budget",
				Parameters: []Parameter{
					{Name: "since_date", Type: "string", Required: false, Description: "Only return transactions on or after this date (ISO date)"},
					{Name: "type", Type: "string", Required: false, Description: "Filter: uncategorized or unapproved"},
					{Name: "last_knowledge_of_server", Type: "int64", Required: false, Description: "Delta sync knowledge"},
				},
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/transactions/{transaction_id}",
				Description: "Get a single transaction",
				Parameters: []Parameter{
					{Name: "transaction_id", Type: "string", Required: true, Description: "UUID of the transaction"},
				},
			},
			{
				Method:      "POST",
				Path:        "/budgets/{budget_id}/transactions",
				Description: "Create a new transaction",
				Parameters: []Parameter{
					{Name: "account_id", Type: "string", Required: true, Description: "UUID of the account"},
					{Name: "date", Type: "string", Required: true, Description: "Transaction date (ISO date)"},
					{Name: "amount", Type: "int64", Required: true, Description: "Amount in milliunits"},
					{Name: "payee_id", Type: "string", Required: false, Description: "UUID of the payee"},
					{Name: "payee_name", Type: "string", Required: false, Description: "Payee name (creates payee if needed)"},
					{Name: "category_id", Type: "string", Required: false, Description: "UUID of the category"},
					{Name: "memo", Type: "string", Required: false, Description: "Transaction memo"},
					{Name: "cleared", Type: "string", Required: false, Description: "Cleared status"},
					{Name: "approved", Type: "bool", Required: false, Description: "Whether approved"},
					{Name: "flag_color", Type: "string", Required: false, Description: "Flag color"},
					{Name: "import_id", Type: "string", Required: false, Description: "Import ID for deduplication"},
					{Name: "subtransactions", Type: "[]subtransaction", Required: false, Description: "Split transaction items"},
				},
			},
			{
				Method:      "PUT",
				Path:        "/budgets/{budget_id}/transactions/{transaction_id}",
				Description: "Update an existing transaction",
				Parameters: []Parameter{
					{Name: "transaction_id", Type: "string", Required: true, Description: "UUID of the transaction"},
				},
			},
			{
				Method:      "DELETE",
				Path:        "/budgets/{budget_id}/transactions/{transaction_id}",
				Description: "Delete a transaction",
				Parameters: []Parameter{
					{Name: "transaction_id", Type: "string", Required: true, Description: "UUID of the transaction"},
				},
			},
			{
				Method:      "POST",
				Path:        "/budgets/{budget_id}/transactions/import",
				Description: "Import transactions from linked accounts",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/accounts/{account_id}/transactions",
				Description: "List transactions for a specific account",
				Parameters: []Parameter{
					{Name: "account_id", Type: "string", Required: true, Description: "UUID of the account"},
					{Name: "since_date", Type: "string", Required: false, Description: "Only return transactions on or after this date"},
				},
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/categories/{category_id}/transactions",
				Description: "List transactions for a specific category",
				Parameters: []Parameter{
					{Name: "category_id", Type: "string", Required: true, Description: "UUID of the category"},
					{Name: "since_date", Type: "string", Required: false, Description: "Only return transactions on or after this date"},
				},
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/payees/{payee_id}/transactions",
				Description: "List transactions for a specific payee",
				Parameters: []Parameter{
					{Name: "payee_id", Type: "string", Required: true, Description: "UUID of the payee"},
					{Name: "since_date", Type: "string", Required: false, Description: "Only return transactions on or after this date"},
				},
			},
		},
		Examples: []Example{
			{Description: "List recent transactions", Command: "nab transaction list"},
			{Description: "List transactions since a date", Command: "nab transaction list --since 2024-01-01"},
			{Description: "Delta: only changes since last call", Command: "nab transaction list --since-last"},
			{Description: "Stream as NDJSON", Command: "nab transaction list --output ndjson"},
			{Description: "Create a transaction", Command: `nab transaction create --account <id> --date 2024-01-15 --amount -50000 --payee "Coffee Shop" --category <id>`},
			{Description: "Update a transaction", Command: `nab transaction update <id> --memo "Updated memo"`},
			{Description: "Delete a transaction", Command: "nab transaction delete <id>"},
		},
	}
}

func registerPayeeSchema() {
	Registry["payee"] = &Schema{
		Name:        "payee",
		Description: "A transaction payee. Payees represent who money was sent to or received from.",
		Fields: []Field{
			{Name: "id", Type: "string", Description: "UUID of the payee", ReadOnly: true},
			{Name: "name", Type: "string", Description: "Name of the payee"},
			{Name: "transfer_account_id", Type: "string", Description: "UUID of the transfer account (for transfer payees)", Nullable: true, ReadOnly: true},
			{Name: "deleted", Type: "bool", Description: "Whether the payee has been deleted", ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/payees",
				Description: "List all payees",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/payees/{payee_id}",
				Description: "Get a single payee",
				Parameters: []Parameter{
					{Name: "payee_id", Type: "string", Required: true, Description: "UUID of the payee"},
				},
			},
			{
				Method:      "PATCH",
				Path:        "/budgets/{budget_id}/payees/{payee_id}",
				Description: "Update a payee (name only)",
				Parameters: []Parameter{
					{Name: "payee_id", Type: "string", Required: true, Description: "UUID of the payee"},
					{Name: "name", Type: "string", Required: true, Description: "New payee name"},
				},
			},
		},
		Examples: []Example{
			{Description: "List all payees", Command: "nab payee list"},
			{Description: "Get a single payee", Command: "nab payee get <id>"},
			{Description: "Rename a payee", Command: `nab payee update <id> --name "New Name"`},
		},
	}
}

func registerMonthSchema() {
	Registry["month"] = &Schema{
		Name:        "month",
		Description: "A budget month summary. Contains income, budgeted, activity, and to-be-budgeted totals.",
		Fields: []Field{
			{Name: "month", Type: "string", Description: "Budget month date (ISO date, first of month)", ReadOnly: true},
			{Name: "note", Type: "string", Description: "Month note", Nullable: true},
			{Name: "income", Type: "int64", Description: "Total income in milliunits", ReadOnly: true},
			{Name: "budgeted", Type: "int64", Description: "Total budgeted in milliunits", ReadOnly: true},
			{Name: "activity", Type: "int64", Description: "Total activity in milliunits", ReadOnly: true},
			{Name: "to_be_budgeted", Type: "int64", Description: "Amount available to budget in milliunits", ReadOnly: true},
			{Name: "age_of_money", Type: "int64", Description: "Age of money in days", Nullable: true, ReadOnly: true},
			{Name: "deleted", Type: "bool", Description: "Whether the month has been deleted", ReadOnly: true},
			{Name: "categories", Type: "[]category", Description: "Category details for this month (in detail responses)", Nullable: true, ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/months",
				Description: "List all budget months",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/months/{month}",
				Description: "Get a single budget month (includes category details)",
				Parameters: []Parameter{
					{Name: "month", Type: "string", Required: true, Description: "Budget month (ISO date, e.g. 2024-01-01) or 'current'"},
				},
			},
		},
		Examples: []Example{
			{Description: "List all budget months", Command: "nab month list"},
			{Description: "Get current month details", Command: "nab month get current"},
		},
	}
}

func registerScheduledTransactionSchema() {
	Registry["scheduled_transaction"] = &Schema{
		Name:        "scheduled_transaction",
		Description: "A scheduled (recurring) transaction. Defines transactions that occur on a regular schedule.",
		Fields: []Field{
			{Name: "id", Type: "string", Description: "UUID of the scheduled transaction", ReadOnly: true},
			{Name: "date_first", Type: "string", Description: "First occurrence date (ISO date)"},
			{Name: "date_next", Type: "string", Description: "Next occurrence date (ISO date)", ReadOnly: true},
			{Name: "frequency", Type: "string", Description: "Recurrence frequency: never, daily, weekly, everyOtherWeek, twiceAMonth, every4Weeks, monthly, everyOtherMonth, every3Months, every4Months, twiceAYear, yearly, everyOtherYear"},
			{Name: "amount", Type: "int64", Description: "Transaction amount in milliunits"},
			{Name: "memo", Type: "string", Description: "Transaction memo", Nullable: true},
			{Name: "flag_color", Type: "string", Description: "Flag color", Nullable: true},
			{Name: "account_id", Type: "string", Description: "UUID of the account"},
			{Name: "account_name", Type: "string", Description: "Name of the account", ReadOnly: true},
			{Name: "payee_id", Type: "string", Description: "UUID of the payee", Nullable: true},
			{Name: "payee_name", Type: "string", Description: "Name of the payee", Nullable: true, ReadOnly: true},
			{Name: "category_id", Type: "string", Description: "UUID of the category", Nullable: true},
			{Name: "category_name", Type: "string", Description: "Name of the category", Nullable: true, ReadOnly: true},
			{Name: "transfer_account_id", Type: "string", Description: "UUID of the transfer account", Nullable: true, ReadOnly: true},
			{Name: "subtransactions", Type: "[]subtransaction", Description: "Split transaction sub-items", Nullable: true},
			{Name: "deleted", Type: "bool", Description: "Whether the scheduled transaction has been deleted", ReadOnly: true},
		},
		Endpoints: []Endpoint{
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/scheduled_transactions",
				Description: "List all scheduled transactions",
			},
			{
				Method:      "GET",
				Path:        "/budgets/{budget_id}/scheduled_transactions/{scheduled_transaction_id}",
				Description: "Get a single scheduled transaction",
				Parameters: []Parameter{
					{Name: "scheduled_transaction_id", Type: "string", Required: true, Description: "UUID of the scheduled transaction"},
				},
			},
			{
				Method:      "POST",
				Path:        "/budgets/{budget_id}/scheduled_transactions",
				Description: "Create a new scheduled transaction",
				Parameters: []Parameter{
					{Name: "account_id", Type: "string", Required: true, Description: "UUID of the account"},
					{Name: "date_first", Type: "string", Required: true, Description: "First occurrence date"},
					{Name: "frequency", Type: "string", Required: true, Description: "Recurrence frequency"},
					{Name: "amount", Type: "int64", Required: true, Description: "Amount in milliunits"},
				},
			},
			{
				Method:      "PUT",
				Path:        "/budgets/{budget_id}/scheduled_transactions/{scheduled_transaction_id}",
				Description: "Update a scheduled transaction",
				Parameters: []Parameter{
					{Name: "scheduled_transaction_id", Type: "string", Required: true, Description: "UUID of the scheduled transaction"},
				},
			},
			{
				Method:      "DELETE",
				Path:        "/budgets/{budget_id}/scheduled_transactions/{scheduled_transaction_id}",
				Description: "Delete a scheduled transaction",
				Parameters: []Parameter{
					{Name: "scheduled_transaction_id", Type: "string", Required: true, Description: "UUID of the scheduled transaction"},
				},
			},
		},
		Examples: []Example{
			{Description: "List all scheduled transactions", Command: "nab scheduled list"},
			{Description: "Delta: only changes since last call", Command: "nab scheduled list --since-last"},
			{Description: "Get a scheduled transaction", Command: "nab scheduled get <id>"},
		},
	}
}
