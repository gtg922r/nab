package api

import (
	"context"
	"fmt"
	"net/url"
)

// GetMonths returns all budget months for the given budget.
func (c *Client) GetMonths(ctx context.Context, budgetID string, serverKnowledge *int64) ([]MonthSummary, int64, error) {
	params := url.Values{}
	if serverKnowledge != nil {
		params.Set("last_knowledge_of_server", fmt.Sprintf("%d", *serverKnowledge))
	}
	var resp struct {
		Data struct {
			Months          []MonthSummary `json:"months"`
			ServerKnowledge int64          `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/months", params, &resp); err != nil {
		return nil, 0, err
	}
	return resp.Data.Months, resp.Data.ServerKnowledge, nil
}

// GetMonth returns a single budget month with category detail.
// The month parameter should be in YYYY-MM-DD format (first of the month),
// or the keyword "current" for the current month.
func (c *Client) GetMonth(ctx context.Context, budgetID, month string) (*MonthDetail, error) {
	var resp struct {
		Data struct {
			Month MonthDetail `json:"month"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/months/"+month, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Month, nil
}
