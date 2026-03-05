package api

import (
	"context"
	"fmt"
	"net/url"
)

// GetCategories returns all category groups with their categories.
func (c *Client) GetCategories(ctx context.Context, budgetID string, serverKnowledge *int64) ([]CategoryGroupWithCategories, int64, error) {
	params := url.Values{}
	if serverKnowledge != nil {
		params.Set("last_knowledge_of_server", fmt.Sprintf("%d", *serverKnowledge))
	}
	var resp struct {
		Data struct {
			CategoryGroups  []CategoryGroupWithCategories `json:"category_groups"`
			ServerKnowledge int64                         `json:"server_knowledge"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/categories", params, &resp); err != nil {
		return nil, 0, err
	}
	return resp.Data.CategoryGroups, resp.Data.ServerKnowledge, nil
}

// GetCategory returns a single category by ID.
func (c *Client) GetCategory(ctx context.Context, budgetID, categoryID string) (*Category, error) {
	var resp struct {
		Data struct {
			Category Category `json:"category"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/budgets/"+budgetID+"/categories/"+categoryID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Category, nil
}

// CreateCategory creates a new category.
func (c *Client) CreateCategory(ctx context.Context, budgetID string, category SaveCategory) (*Category, error) {
	body := struct {
		Category SaveCategory `json:"category"`
	}{Category: category}
	var resp struct {
		Data struct {
			Category Category `json:"category"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/budgets/"+budgetID+"/categories", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Category, nil
}

// UpdateCategory updates an existing category.
func (c *Client) UpdateCategory(ctx context.Context, budgetID, categoryID string, category SaveCategory) (*Category, error) {
	body := struct {
		Category SaveCategory `json:"category"`
	}{Category: category}
	var resp struct {
		Data struct {
			Category Category `json:"category"`
		} `json:"data"`
	}
	if err := c.patch(ctx, "/budgets/"+budgetID+"/categories/"+categoryID, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Category, nil
}

// UpdateMonthCategory updates the budgeted amount for a category in a specific month.
// The month parameter should be in YYYY-MM-DD format (first of the month).
func (c *Client) UpdateMonthCategory(ctx context.Context, budgetID, categoryID, month string, data SaveMonthCategory) (*Category, error) {
	body := struct {
		Category SaveMonthCategory `json:"category"`
	}{Category: data}
	var resp struct {
		Data struct {
			Category Category `json:"category"`
		} `json:"data"`
	}
	path := "/budgets/" + budgetID + "/months/" + month + "/categories/" + categoryID
	if err := c.patch(ctx, path, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data.Category, nil
}
