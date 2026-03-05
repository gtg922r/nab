package api

import (
	"context"
	"fmt"
	"net/url"
)

// txnFilterParams converts a TransactionFilter to URL query parameters.
func txnFilterParams(opts TransactionFilter) url.Values {
	params := url.Values{}
	if opts.SinceDate != nil {
		params.Set("since_date", *opts.SinceDate)
	}
	if opts.Type != nil {
		params.Set("type", *opts.Type)
	}
	if opts.ServerKnowledge != nil {
		params.Set("last_knowledge_of_server", fmt.Sprintf("%d", *opts.ServerKnowledge))
	}
	return params
}

// GetTransactions returns transactions for the given budget.
func (c *Client) GetTransactions(ctx context.Context, budgetID string, opts TransactionFilter) ([]TransactionDetail, int64, error) {
	var resp struct {
		Data struct {
			Transactions    []TransactionDetail `json:"transactions"`
			ServerKnowledge int64               `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/transactions", txnFilterParams(opts), &resp); err != nil {
		return nil, 0, err
	}
	return resp.Data.Transactions, resp.Data.ServerKnowledge, nil
}

// GetTransaction returns a single transaction by ID.
func (c *Client) GetTransaction(ctx context.Context, budgetID, transactionID string) (*TransactionDetail, error) {
	var resp struct {
		Data struct {
			Transaction TransactionDetail `json:"transaction"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/transactions/"+transactionID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Transaction, nil
}

// CreateTransaction creates a single transaction.
func (c *Client) CreateTransaction(ctx context.Context, budgetID string, txn SaveTransaction) (*TransactionDetail, error) {
	body := struct {
		Transaction SaveTransaction `json:"transaction"`
	}{Transaction: txn}
	var resp struct {
		Data struct {
			Transaction TransactionDetail `json:"transaction"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/budgets/"+budgetID+"/transactions", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Transaction, nil
}

// CreateTransactions creates multiple transactions in a single request.
// Returns the created transactions and any duplicate import IDs that were skipped.
func (c *Client) CreateTransactions(ctx context.Context, budgetID string, txns []SaveTransaction) ([]TransactionDetail, []string, error) {
	body := struct {
		Transactions []SaveTransaction `json:"transactions"`
	}{Transactions: txns}
	var resp struct {
		Data struct {
			Transactions       []TransactionDetail `json:"transactions"`
			DuplicateImportIDs []string            `json:"duplicate_import_ids"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/budgets/"+budgetID+"/transactions", body, &resp); err != nil {
		return nil, nil, err
	}
	return resp.Data.Transactions, resp.Data.DuplicateImportIDs, nil
}

// UpdateTransaction updates a single transaction.
func (c *Client) UpdateTransaction(ctx context.Context, budgetID, transactionID string, txn SaveTransaction) (*TransactionDetail, error) {
	body := struct {
		Transaction SaveTransaction `json:"transaction"`
	}{Transaction: txn}
	var resp struct {
		Data struct {
			Transaction TransactionDetail `json:"transaction"`
		} `json:"data"`
	}
	if err := c.put(ctx, "/budgets/"+budgetID+"/transactions/"+transactionID, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Transaction, nil
}

// UpdateTransactions updates multiple transactions in a single request.
func (c *Client) UpdateTransactions(ctx context.Context, budgetID string, txns []SaveTransactionWithID) ([]TransactionDetail, error) {
	body := struct {
		Transactions []SaveTransactionWithID `json:"transactions"`
	}{Transactions: txns}
	var resp struct {
		Data struct {
			Transactions []TransactionDetail `json:"transactions"`
		} `json:"data"`
	}
	if err := c.patch(ctx, "/budgets/"+budgetID+"/transactions", body, &resp); err != nil {
		return nil, err
	}
	return resp.Data.Transactions, nil
}

// DeleteTransaction deletes a transaction by ID.
func (c *Client) DeleteTransaction(ctx context.Context, budgetID, transactionID string) error {
	var resp struct {
		Data struct {
			Transaction TransactionDetail `json:"transaction"`
		} `json:"data"`
	}
	return c.delete(ctx, "/budgets/"+budgetID+"/transactions/"+transactionID, &resp)
}

// ImportTransactions triggers an import of linked account transactions.
// Returns the IDs of any transactions that were imported.
func (c *Client) ImportTransactions(ctx context.Context, budgetID string) ([]string, error) {
	var resp struct {
		Data struct {
			TransactionIDs []string `json:"transaction_ids"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/budgets/"+budgetID+"/transactions/import", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data.TransactionIDs, nil
}

// GetTransactionsByAccount returns transactions for a specific account.
func (c *Client) GetTransactionsByAccount(ctx context.Context, budgetID, accountID string, opts TransactionFilter) ([]TransactionDetail, error) {
	var resp struct {
		Data struct {
			Transactions []TransactionDetail `json:"transactions"`
		} `json:"data"`
	}
	path := "/budgets/" + budgetID + "/accounts/" + accountID + "/transactions"
	if err := c.get(ctx, path, txnFilterParams(opts), &resp); err != nil {
		return nil, err
	}
	return resp.Data.Transactions, nil
}

// GetTransactionsByCategory returns transactions for a specific category.
// Returns HybridTransaction which may represent transactions or subtransactions.
func (c *Client) GetTransactionsByCategory(ctx context.Context, budgetID, categoryID string, opts TransactionFilter) ([]HybridTransaction, error) {
	var resp struct {
		Data struct {
			Transactions []HybridTransaction `json:"transactions"`
		} `json:"data"`
	}
	path := "/budgets/" + budgetID + "/categories/" + categoryID + "/transactions"
	if err := c.get(ctx, path, txnFilterParams(opts), &resp); err != nil {
		return nil, err
	}
	return resp.Data.Transactions, nil
}

// GetTransactionsByPayee returns transactions for a specific payee.
func (c *Client) GetTransactionsByPayee(ctx context.Context, budgetID, payeeID string, opts TransactionFilter) ([]HybridTransaction, error) {
	var resp struct {
		Data struct {
			Transactions []HybridTransaction `json:"transactions"`
		} `json:"data"`
	}
	path := "/budgets/" + budgetID + "/payees/" + payeeID + "/transactions"
	if err := c.get(ctx, path, txnFilterParams(opts), &resp); err != nil {
		return nil, err
	}
	return resp.Data.Transactions, nil
}
