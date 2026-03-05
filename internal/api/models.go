// Package api provides Go types and an HTTP client for the YNAB API v1.
package api

// ---------------------------------------------------------------------------
// Enums (string constants)
// ---------------------------------------------------------------------------

// AccountType represents the type of an account.
type AccountType = string

const (
	AccountChecking       AccountType = "checking"
	AccountSavings        AccountType = "savings"
	AccountCash           AccountType = "cash"
	AccountCreditCard     AccountType = "creditCard"
	AccountLineOfCredit   AccountType = "lineOfCredit"
	AccountOtherAsset     AccountType = "otherAsset"
	AccountOtherLiability AccountType = "otherLiability"
	AccountMortgage       AccountType = "mortgage"
	AccountAutoLoan       AccountType = "autoLoan"
	AccountStudentLoan    AccountType = "studentLoan"
	AccountPersonalLoan   AccountType = "personalLoan"
	AccountMedicalDebt    AccountType = "medicalDebt"
	AccountOtherDebt      AccountType = "otherDebt"
)

// ClearedStatus represents a transaction's cleared state.
type ClearedStatus = string

const (
	ClearedStatusCleared    ClearedStatus = "cleared"
	ClearedStatusUncleared  ClearedStatus = "uncleared"
	ClearedStatusReconciled ClearedStatus = "reconciled"
)

// FlagColor represents a transaction flag color.
type FlagColor = string

const (
	FlagRed    FlagColor = "red"
	FlagOrange FlagColor = "orange"
	FlagYellow FlagColor = "yellow"
	FlagGreen  FlagColor = "green"
	FlagBlue   FlagColor = "blue"
	FlagPurple FlagColor = "purple"
)

// TransactionType filters for transaction queries.
type TransactionType = string

const (
	TransactionTypeUncategorized TransactionType = "uncategorized"
	TransactionTypeUnapproved    TransactionType = "unapproved"
)

// GoalType represents the goal type for a category.
type GoalType = string

const (
	GoalTargetBalance      GoalType = "TB"
	GoalTargetBalanceByDate GoalType = "TBD"
	GoalMonthlyFunding     GoalType = "MF"
	GoalPlanYourSpending   GoalType = "NEED"
	GoalDebt               GoalType = "DEBT"
)

// Frequency represents the recurrence frequency of a scheduled transaction.
type Frequency = string

const (
	FrequencyNever         Frequency = "never"
	FrequencyDaily         Frequency = "daily"
	FrequencyWeekly        Frequency = "weekly"
	FrequencyEveryOtherWeek Frequency = "everyOtherWeek"
	FrequencyTwiceAMonth   Frequency = "twiceAMonth"
	FrequencyEvery4Weeks   Frequency = "every4Weeks"
	FrequencyMonthly       Frequency = "monthly"
	FrequencyEveryOtherMonth Frequency = "everyOtherMonth"
	FrequencyEvery3Months  Frequency = "every3Months"
	FrequencyEvery4Months  Frequency = "every4Months"
	FrequencyTwiceAYear    Frequency = "twiceAYear"
	FrequencyYearly        Frequency = "yearly"
	FrequencyEveryOtherYear Frequency = "everyOtherYear"
)

// DebtTransactionType represents debt-related transaction types.
type DebtTransactionType = string

const (
	DebtPayment  DebtTransactionType = "payment"
	DebtRefund   DebtTransactionType = "refund"
	DebtFee      DebtTransactionType = "fee"
	DebtInterest DebtTransactionType = "interest"
	DebtEscrow   DebtTransactionType = "escrow"
	DebtBalAdj   DebtTransactionType = "balanceAdjustment"
	DebtCredit   DebtTransactionType = "credit"
	DebtCharge   DebtTransactionType = "charge"
)

// ---------------------------------------------------------------------------
// Error types
// ---------------------------------------------------------------------------

// ErrorResponse is the top-level error envelope from the API.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail is the YNAB API error body.
type ErrorDetail struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

// ---------------------------------------------------------------------------
// User
// ---------------------------------------------------------------------------

// User represents a YNAB user.
type User struct {
	ID string `json:"id"`
}

// ---------------------------------------------------------------------------
// Date / Currency formats
// ---------------------------------------------------------------------------

// DateFormat represents a budget's date format setting.
type DateFormat struct {
	Format string `json:"format"`
}

// CurrencyFormat represents a budget's currency format setting.
type CurrencyFormat struct {
	ISOCode          string `json:"iso_code"`
	ExampleFormat    string `json:"example_format"`
	DecimalDigits    int    `json:"decimal_digits"`
	DecimalSeparator string `json:"decimal_separator"`
	SymbolFirst      bool   `json:"symbol_first"`
	GroupSeparator   string `json:"group_separator"`
	CurrencySymbol   string `json:"currency_symbol"`
	DisplaySymbol    bool   `json:"display_symbol"`
}

// ---------------------------------------------------------------------------
// Budget
// ---------------------------------------------------------------------------

// BudgetSummary is the lightweight budget representation returned by list.
type BudgetSummary struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	LastModifiedOn *string         `json:"last_modified_on"`
	FirstMonth     *string         `json:"first_month"`
	LastMonth      *string         `json:"last_month"`
	DateFormat     *DateFormat     `json:"date_format"`
	CurrencyFormat *CurrencyFormat `json:"currency_format"`
	Accounts       []Account       `json:"accounts"`
}

// BudgetDetail is the full budget with all nested resources.
type BudgetDetail struct {
	ID                    string                        `json:"id"`
	Name                  string                        `json:"name"`
	LastModifiedOn        *string                       `json:"last_modified_on"`
	FirstMonth            *string                       `json:"first_month"`
	LastMonth             *string                       `json:"last_month"`
	DateFormat            *DateFormat                   `json:"date_format"`
	CurrencyFormat        *CurrencyFormat               `json:"currency_format"`
	Accounts              []Account                     `json:"accounts"`
	Payees                []Payee                       `json:"payees"`
	PayeeLocations        []PayeeLocation               `json:"payee_locations"`
	CategoryGroups        []CategoryGroupWithCategories  `json:"category_groups"`
	Categories            []Category                    `json:"categories"`
	Months                []MonthDetail                 `json:"months"`
	Transactions          []TransactionSummary          `json:"transactions"`
	Subtransactions       []SubTransaction              `json:"subtransactions"`
	ScheduledTransactions []ScheduledTransactionSummary  `json:"scheduled_transactions"`
	ScheduledSubtransactions []ScheduledSubTransaction   `json:"scheduled_subtransactions"`
}

// BudgetSettings holds a budget's display settings.
type BudgetSettings struct {
	DateFormat     DateFormat     `json:"date_format"`
	CurrencyFormat CurrencyFormat `json:"currency_format"`
}

// ---------------------------------------------------------------------------
// Account
// ---------------------------------------------------------------------------

// Account represents a YNAB account.
type Account struct {
	ID                  string       `json:"id"`
	Name                string       `json:"name"`
	Type                AccountType  `json:"type"`
	OnBudget            bool         `json:"on_budget"`
	Closed              bool         `json:"closed"`
	Note                *string      `json:"note"`
	Balance             int64        `json:"balance"`
	ClearedBalance      int64        `json:"cleared_balance"`
	UnclearedBalance    int64        `json:"uncleared_balance"`
	TransferPayeeID     *string      `json:"transfer_payee_id"`
	DirectImportLinked  *bool        `json:"direct_import_linked"`
	DirectImportInError *bool        `json:"direct_import_in_error"`
	LastReconciledAt    *string      `json:"last_reconciled_at"`
	DebtOriginalBalance *int64       `json:"debt_original_balance"`
	DebtInterestRates   map[string]int64 `json:"debt_interest_rates"`
	DebtMinimumPayments map[string]int64 `json:"debt_minimum_payments"`
	DebtEscrowAmounts   map[string]int64 `json:"debt_escrow_amounts"`
	Deleted             bool         `json:"deleted"`
}

// SaveAccount is the payload for creating a new account.
type SaveAccount struct {
	Name    string      `json:"name"`
	Type    AccountType `json:"type"`
	Balance int64       `json:"balance"`
}

// ---------------------------------------------------------------------------
// Category
// ---------------------------------------------------------------------------

// Category represents a YNAB budget category.
type Category struct {
	ID                      string  `json:"id"`
	CategoryGroupID         string  `json:"category_group_id"`
	CategoryGroupName       *string `json:"category_group_name"`
	Name                    string  `json:"name"`
	Hidden                  bool    `json:"hidden"`
	OriginalCategoryGroupID *string `json:"original_category_group_id"`
	Note                    *string `json:"note"`
	Budgeted                int64   `json:"budgeted"`
	Activity                int64   `json:"activity"`
	Balance                 int64   `json:"balance"`
	GoalType                *string `json:"goal_type"`
	GoalDay                 *int    `json:"goal_day"`
	GoalCadence             *int    `json:"goal_cadence"`
	GoalCadenceFrequency    *int    `json:"goal_cadence_frequency"`
	GoalCreationMonth       *string `json:"goal_creation_month"`
	GoalTarget              *int64  `json:"goal_target"`
	GoalTargetMonth         *string `json:"goal_target_month"`
	GoalPercentageComplete  *int    `json:"goal_percentage_complete"`
	GoalMonthsToBudget      *int    `json:"goal_months_to_budget"`
	GoalUnderFunded         *int64  `json:"goal_under_funded"`
	GoalOverallFunded       *int64  `json:"goal_overall_funded"`
	GoalOverallLeft         *int64  `json:"goal_overall_left"`
	Deleted                 bool    `json:"deleted"`
}

// CategoryGroup represents a YNAB category group (without nested categories).
type CategoryGroup struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Hidden  bool   `json:"hidden"`
	Deleted bool   `json:"deleted"`
}

// CategoryGroupWithCategories is a category group including its child categories.
type CategoryGroupWithCategories struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Hidden     bool       `json:"hidden"`
	Deleted    bool       `json:"deleted"`
	Categories []Category `json:"categories"`
}

// SaveCategory is the payload for creating or updating a category.
type SaveCategory struct {
	Name            *string `json:"name,omitempty"`
	Note            *string `json:"note,omitempty"`
	CategoryGroupID *string `json:"category_group_id,omitempty"`
	GoalTarget      *int64  `json:"goal_target,omitempty"`
	GoalTargetMonth *string `json:"goal_target_month,omitempty"`
}

// SaveMonthCategory is the payload for updating a single month's budgeted amount.
type SaveMonthCategory struct {
	Budgeted int64 `json:"budgeted"`
}

// ---------------------------------------------------------------------------
// Payee
// ---------------------------------------------------------------------------

// Payee represents a YNAB payee.
type Payee struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	TransferAccountID *string `json:"transfer_account_id"`
	Deleted           bool    `json:"deleted"`
}

// SavePayee is the payload for updating a payee.
type SavePayee struct {
	Name string `json:"name"`
}

// PayeeLocation represents a location associated with a payee.
type PayeeLocation struct {
	ID        string  `json:"id"`
	PayeeID   string  `json:"payee_id"`
	Latitude  string  `json:"latitude"`
	Longitude string  `json:"longitude"`
	Deleted   bool    `json:"deleted"`
}

// ---------------------------------------------------------------------------
// Transaction
// ---------------------------------------------------------------------------

// TransactionSummary represents a transaction without subtransactions.
type TransactionSummary struct {
	ID                    string         `json:"id"`
	Date                  string         `json:"date"`
	Amount                int64          `json:"amount"`
	Memo                  *string        `json:"memo"`
	Cleared               ClearedStatus  `json:"cleared"`
	Approved              bool           `json:"approved"`
	FlagColor             *string        `json:"flag_color"`
	FlagName              *string        `json:"flag_name"`
	AccountID             string         `json:"account_id"`
	PayeeID               *string        `json:"payee_id"`
	CategoryID            *string        `json:"category_id"`
	TransferAccountID     *string        `json:"transfer_account_id"`
	TransferTransactionID *string        `json:"transfer_transaction_id"`
	MatchedTransactionID  *string        `json:"matched_transaction_id"`
	ImportID              *string        `json:"import_id"`
	ImportPayeeName       *string        `json:"import_payee_name"`
	ImportPayeeNameOriginal *string      `json:"import_payee_name_original"`
	DebtTransactionType   *string        `json:"debt_transaction_type"`
	Deleted               bool           `json:"deleted"`
}

// TransactionDetail is a transaction including subtransactions.
type TransactionDetail struct {
	ID                    string           `json:"id"`
	Date                  string           `json:"date"`
	Amount                int64            `json:"amount"`
	Memo                  *string          `json:"memo"`
	Cleared               ClearedStatus    `json:"cleared"`
	Approved              bool             `json:"approved"`
	FlagColor             *string          `json:"flag_color"`
	FlagName              *string          `json:"flag_name"`
	AccountID             string           `json:"account_id"`
	AccountName           string           `json:"account_name"`
	PayeeID               *string          `json:"payee_id"`
	PayeeName             *string          `json:"payee_name"`
	CategoryID            *string          `json:"category_id"`
	CategoryName          *string          `json:"category_name"`
	TransferAccountID     *string          `json:"transfer_account_id"`
	TransferTransactionID *string          `json:"transfer_transaction_id"`
	MatchedTransactionID  *string          `json:"matched_transaction_id"`
	ImportID              *string          `json:"import_id"`
	ImportPayeeName       *string          `json:"import_payee_name"`
	ImportPayeeNameOriginal *string        `json:"import_payee_name_original"`
	DebtTransactionType   *string          `json:"debt_transaction_type"`
	Deleted               bool             `json:"deleted"`
	Subtransactions       []SubTransaction `json:"subtransactions"`
}

// HybridTransaction is used when listing transactions by category or payee.
// It includes resolved names and a type field indicating "transaction" or
// "subtransaction".
type HybridTransaction struct {
	ID                    string        `json:"id"`
	Date                  string        `json:"date"`
	Amount                int64         `json:"amount"`
	Memo                  *string       `json:"memo"`
	Cleared               ClearedStatus `json:"cleared"`
	Approved              bool          `json:"approved"`
	FlagColor             *string       `json:"flag_color"`
	FlagName              *string       `json:"flag_name"`
	AccountID             string        `json:"account_id"`
	AccountName           string        `json:"account_name"`
	PayeeID               *string       `json:"payee_id"`
	PayeeName             *string       `json:"payee_name"`
	CategoryID            *string       `json:"category_id"`
	CategoryName          *string       `json:"category_name"`
	TransferAccountID     *string       `json:"transfer_account_id"`
	TransferTransactionID *string       `json:"transfer_transaction_id"`
	MatchedTransactionID  *string       `json:"matched_transaction_id"`
	ImportID              *string       `json:"import_id"`
	ImportPayeeName       *string       `json:"import_payee_name"`
	ImportPayeeNameOriginal *string     `json:"import_payee_name_original"`
	DebtTransactionType   *string       `json:"debt_transaction_type"`
	Deleted               bool          `json:"deleted"`
	Type                  string        `json:"type"`
	ParentTransactionID   *string       `json:"parent_transaction_id"`
}

// SubTransaction is a split within a parent transaction.
type SubTransaction struct {
	ID                    string  `json:"id"`
	TransactionID         string  `json:"transaction_id"`
	Amount                int64   `json:"amount"`
	Memo                  *string `json:"memo"`
	PayeeID               *string `json:"payee_id"`
	PayeeName             *string `json:"payee_name"`
	CategoryID            *string `json:"category_id"`
	CategoryName          *string `json:"category_name"`
	TransferAccountID     *string `json:"transfer_account_id"`
	TransferTransactionID *string `json:"transfer_transaction_id"`
	Deleted               bool    `json:"deleted"`
}

// SaveTransaction is the payload for creating or updating a transaction.
type SaveTransaction struct {
	AccountID      string             `json:"account_id"`
	Date           string             `json:"date"`
	Amount         int64              `json:"amount"`
	PayeeID        *string            `json:"payee_id,omitempty"`
	PayeeName      *string            `json:"payee_name,omitempty"`
	CategoryID     *string            `json:"category_id,omitempty"`
	Memo           *string            `json:"memo,omitempty"`
	Cleared        *ClearedStatus     `json:"cleared,omitempty"`
	Approved       *bool              `json:"approved,omitempty"`
	FlagColor      *FlagColor         `json:"flag_color,omitempty"`
	FlagName       *string            `json:"flag_name,omitempty"`
	ImportID       *string            `json:"import_id,omitempty"`
	Subtransactions []SaveSubTransaction `json:"subtransactions,omitempty"`
}

// SaveTransactionWithID is a SaveTransaction that includes the transaction ID
// for bulk update operations.
type SaveTransactionWithID struct {
	ID             string             `json:"id"`
	AccountID      string             `json:"account_id"`
	Date           string             `json:"date"`
	Amount         int64              `json:"amount"`
	PayeeID        *string            `json:"payee_id,omitempty"`
	PayeeName      *string            `json:"payee_name,omitempty"`
	CategoryID     *string            `json:"category_id,omitempty"`
	Memo           *string            `json:"memo,omitempty"`
	Cleared        *ClearedStatus     `json:"cleared,omitempty"`
	Approved       *bool              `json:"approved,omitempty"`
	FlagColor      *FlagColor         `json:"flag_color,omitempty"`
	FlagName       *string            `json:"flag_name,omitempty"`
	ImportID       *string            `json:"import_id,omitempty"`
	Subtransactions []SaveSubTransaction `json:"subtransactions,omitempty"`
}

// SaveSubTransaction is the payload for a subtransaction within a split.
type SaveSubTransaction struct {
	Amount     int64   `json:"amount"`
	PayeeID    *string `json:"payee_id,omitempty"`
	PayeeName  *string `json:"payee_name,omitempty"`
	CategoryID *string `json:"category_id,omitempty"`
	Memo       *string `json:"memo,omitempty"`
}

// TransactionFilter holds optional query parameters for listing transactions.
type TransactionFilter struct {
	SinceDate       *string `json:"since_date,omitempty"`
	Type            *string `json:"type,omitempty"`
	ServerKnowledge *int64  `json:"last_knowledge_of_server,omitempty"`
}

// ---------------------------------------------------------------------------
// Scheduled Transaction
// ---------------------------------------------------------------------------

// ScheduledTransactionSummary represents a scheduled transaction without subs.
type ScheduledTransactionSummary struct {
	ID                string    `json:"id"`
	DateFirst         string    `json:"date_first"`
	DateNext          string    `json:"date_next"`
	Frequency         Frequency `json:"frequency"`
	Amount            int64     `json:"amount"`
	Memo              *string   `json:"memo"`
	FlagColor         *string   `json:"flag_color"`
	FlagName          *string   `json:"flag_name"`
	AccountID         string    `json:"account_id"`
	PayeeID           *string   `json:"payee_id"`
	CategoryID        *string   `json:"category_id"`
	TransferAccountID *string   `json:"transfer_account_id"`
	Deleted           bool      `json:"deleted"`
}

// ScheduledTransactionDetail is a scheduled transaction with subtransactions.
type ScheduledTransactionDetail struct {
	ID                    string                    `json:"id"`
	DateFirst             string                    `json:"date_first"`
	DateNext              string                    `json:"date_next"`
	Frequency             Frequency                 `json:"frequency"`
	Amount                int64                     `json:"amount"`
	Memo                  *string                   `json:"memo"`
	FlagColor             *string                   `json:"flag_color"`
	FlagName              *string                   `json:"flag_name"`
	AccountID             string                    `json:"account_id"`
	AccountName           string                    `json:"account_name"`
	PayeeID               *string                   `json:"payee_id"`
	PayeeName             *string                   `json:"payee_name"`
	CategoryID            *string                   `json:"category_id"`
	CategoryName          *string                   `json:"category_name"`
	TransferAccountID     *string                   `json:"transfer_account_id"`
	Deleted               bool                      `json:"deleted"`
	Subtransactions       []ScheduledSubTransaction `json:"subtransactions"`
}

// ScheduledSubTransaction is a split within a scheduled transaction.
type ScheduledSubTransaction struct {
	ID                        string  `json:"id"`
	ScheduledTransactionID    string  `json:"scheduled_transaction_id"`
	Amount                    int64   `json:"amount"`
	Memo                      *string `json:"memo"`
	PayeeID                   *string `json:"payee_id"`
	CategoryID                *string `json:"category_id"`
	TransferAccountID         *string `json:"transfer_account_id"`
	Deleted                   bool    `json:"deleted"`
}

// SaveScheduledTransaction is the payload for creating/updating scheduled txns.
type SaveScheduledTransaction struct {
	AccountID   string     `json:"account_id"`
	DateFirst   string     `json:"date_first"`
	Frequency   Frequency  `json:"frequency"`
	Amount      int64      `json:"amount"`
	PayeeID     *string    `json:"payee_id,omitempty"`
	PayeeName   *string    `json:"payee_name,omitempty"`
	CategoryID  *string    `json:"category_id,omitempty"`
	Memo        *string    `json:"memo,omitempty"`
	FlagColor   *FlagColor `json:"flag_color,omitempty"`
}

// ---------------------------------------------------------------------------
// Month
// ---------------------------------------------------------------------------

// MonthSummary represents a single budget month in a list.
type MonthSummary struct {
	Month      string `json:"month"`
	Note       *string `json:"note"`
	Income     int64  `json:"income"`
	Budgeted   int64  `json:"budgeted"`
	Activity   int64  `json:"activity"`
	ToBeBudgeted int64 `json:"to_be_budgeted"`
	AgeOfMoney *int   `json:"age_of_money"`
	Deleted    bool   `json:"deleted"`
}

// MonthDetail is a single budget month including its category breakdown.
type MonthDetail struct {
	Month        string     `json:"month"`
	Note         *string    `json:"note"`
	Income       int64      `json:"income"`
	Budgeted     int64      `json:"budgeted"`
	Activity     int64      `json:"activity"`
	ToBeBudgeted int64      `json:"to_be_budgeted"`
	AgeOfMoney   *int       `json:"age_of_money"`
	Deleted      bool       `json:"deleted"`
	Categories   []Category `json:"categories"`
}

// ---------------------------------------------------------------------------
// Generic data wrappers used for JSON unmarshalling of API responses.
// These are used internally by the client methods.
// ---------------------------------------------------------------------------

type dataWrapper[T any] struct {
	Data T `json:"data"`
}

type serverKnowledgeData[T any] struct {
	ServerKnowledge int64 `json:"server_knowledge"`
	Inner           T     // not used directly; see specific response types
}
