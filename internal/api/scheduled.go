package api

import (
	"context"
	"fmt"
	"net/url"
)

// GetScheduledTransactions returns all scheduled transactions for the given budget.
func (c *Client) GetScheduledTransactions(ctx context.Context, budgetID string, serverKnowledge *int64) ([]ScheduledTransactionDetail, int64, error) {
	params := url.Values{}
	if serverKnowledge != nil {
		params.Set("last_knowledge_of_server", fmt.Sprintf("%d", *serverKnowledge))
	}
	var resp struct {
		Data struct {
			ScheduledTransactions []ScheduledTransactionDetail `json:"scheduled_transactions"`
			ServerKnowledge       int64                        `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/scheduled_transactions", params, &resp); err != nil {
		return nil, 0, err
	}
	return resp.Data.ScheduledTransactions, resp.Data.ServerKnowledge, nil
}

// GetScheduledTransaction returns a single scheduled transaction by ID.
func (c *Client) GetScheduledTransaction(ctx context.Context, budgetID, scheduledID string) (*ScheduledTransactionDetail, error) {
	var resp struct {
		Data struct {
			ScheduledTransaction ScheduledTransactionDetail `json:"scheduled_transaction"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/scheduled_transactions/"+scheduledID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.ScheduledTransaction, nil
}

// CreateScheduledTransaction creates a new scheduled transaction.
func (c *Client) CreateScheduledTransaction(ctx context.Context, budgetID string, txn SaveScheduledTransaction) (*ScheduledTransactionDetail, error) {
	body := struct {
		ScheduledTransaction SaveScheduledTransaction `json:"scheduled_transaction"`
	}{ScheduledTransaction: txn}
	var resp struct {
		Data struct {
			ScheduledTransaction ScheduledTransactionDetail `json:"scheduled_transaction"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/budgets/"+budgetID+"/scheduled_transactions", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.ScheduledTransaction, nil
}

// UpdateScheduledTransaction updates an existing scheduled transaction.
func (c *Client) UpdateScheduledTransaction(ctx context.Context, budgetID, scheduledID string, txn SaveScheduledTransaction) (*ScheduledTransactionDetail, error) {
	body := struct {
		ScheduledTransaction SaveScheduledTransaction `json:"scheduled_transaction"`
	}{ScheduledTransaction: txn}
	var resp struct {
		Data struct {
			ScheduledTransaction ScheduledTransactionDetail `json:"scheduled_transaction"`
		} `json:"data"`
	}
	if err := c.put(ctx, "/budgets/"+budgetID+"/scheduled_transactions/"+scheduledID, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.ScheduledTransaction, nil
}

// DeleteScheduledTransaction deletes a scheduled transaction by ID.
func (c *Client) DeleteScheduledTransaction(ctx context.Context, budgetID, scheduledID string) error {
	var resp struct {
		Data struct {
			ScheduledTransaction ScheduledTransactionDetail `json:"scheduled_transaction"`
		} `json:"data"`
	}
	return c.delete(ctx, "/budgets/"+budgetID+"/scheduled_transactions/"+scheduledID, &resp)
}
