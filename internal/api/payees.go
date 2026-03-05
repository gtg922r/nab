package api

import (
	"context"
	"fmt"
	"net/url"
)

// GetPayees returns all payees for the given budget.
func (c *Client) GetPayees(ctx context.Context, budgetID string, serverKnowledge *int64) ([]Payee, int64, error) {
	params := url.Values{}
	if serverKnowledge != nil {
		params.Set("last_knowledge_of_server", fmt.Sprintf("%d", *serverKnowledge))
	}
	var resp struct {
		Data struct {
			Payees          []Payee `json:"payees"`
			ServerKnowledge int64   `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/payees", params, &resp); err != nil {
		return nil, 0, err
	}
	return resp.Data.Payees, resp.Data.ServerKnowledge, nil
}

// GetPayee returns a single payee by ID.
func (c *Client) GetPayee(ctx context.Context, budgetID, payeeID string) (*Payee, error) {
	var resp struct {
		Data struct {
			Payee Payee `json:"payee"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/payees/"+payeeID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Payee, nil
}

// UpdatePayee updates a payee's name.
func (c *Client) UpdatePayee(ctx context.Context, budgetID, payeeID string, payee SavePayee) (*Payee, error) {
	body := struct {
		Payee SavePayee `json:"payee"`
	}{Payee: payee}
	var resp struct {
		Data struct {
			Payee Payee `json:"payee"`
		} `json:"data"`
	}
	if err := c.patch(ctx, "/budgets/"+budgetID+"/payees/"+payeeID, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Payee, nil
}
