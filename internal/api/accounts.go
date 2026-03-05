package api

import (
	"context"
	"fmt"
	"net/url"
)

// GetAccounts returns all accounts for the given budget.
// If serverKnowledge is non-nil, only changes since that value are returned.
func (c *Client) GetAccounts(ctx context.Context, budgetID string, serverKnowledge *int64) ([]Account, int64, error) {
	params := url.Values{}
	if serverKnowledge != nil {
		params.Set("last_knowledge_of_server", fmt.Sprintf("%d", *serverKnowledge))
	}
	var resp struct {
		Data struct {
			Accounts        []Account `json:"accounts"`
			ServerKnowledge int64     `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/accounts", params, &resp); err != nil {
		return nil, 0, err
	}
	return resp.Data.Accounts, resp.Data.ServerKnowledge, nil
}

// GetAccount returns a single account.
func (c *Client) GetAccount(ctx context.Context, budgetID, accountID string) (*Account, error) {
	var resp struct {
		Data struct {
			Account Account `json:"account"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/accounts/"+accountID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Account, nil
}

// CreateAccount creates a new account in the given budget.
func (c *Client) CreateAccount(ctx context.Context, budgetID string, account SaveAccount) (*Account, error) {
	body := struct {
		Account SaveAccount `json:"account"`
	}{Account: account}
	var resp struct {
		Data struct {
			Account Account `json:"account"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/budgets/"+budgetID+"/accounts", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Account, nil
}
