package api

import "context"

// GetBudgets returns all budgets for the authenticated user.
func (c *Client) GetBudgets(ctx context.Context) ([]BudgetSummary, error) {
	var resp struct {
		Data struct {
			Budgets []BudgetSummary `json:"budgets"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data.Budgets, nil
}

// GetBudget returns a single budget with all nested resources.
// The returned int64 is the server_knowledge value for delta requests.
func (c *Client) GetBudget(ctx context.Context, budgetID string) (*BudgetDetail, int64, error) {
	var resp struct {
		Data struct {
			Budget          BudgetDetail `json:"budget"`
			ServerKnowledge int64        `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID, nil, &resp); err != nil {
		return nil, 0, err
	}
	return &resp.Data.Budget, resp.Data.ServerKnowledge, nil
}

// GetBudgetSettings returns the date and currency format settings for a budget.
func (c *Client) GetBudgetSettings(ctx context.Context, budgetID string) (*BudgetSettings, error) {
	var resp struct {
		Data struct {
			Settings BudgetSettings `json:"settings"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/settings", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Settings, nil
}
