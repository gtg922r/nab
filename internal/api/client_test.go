package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// helper: newTestServer creates an httptest.Server that records the last
// request and responds with the given status and body.
func newTestServer(t *testing.T, status int, body interface{}) (*httptest.Server, *http.Request) {
	t.Helper()
	var lastReq *http.Request
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastReq = r
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}))
	t.Cleanup(ts.Close)
	// We can't return a pointer to lastReq directly because it's nil initially;
	// callers should use the returned *http.Request via a wrapper. Instead we
	// return a dummy and provide a channel-based helper below.
	return ts, lastReq
}

func TestNewClient_Defaults(t *testing.T) {
	c := NewClient("test-token")
	if c.baseURL != DefaultBaseURL {
		t.Errorf("expected base URL %s, got %s", DefaultBaseURL, c.baseURL)
	}
	if c.token != "test-token" {
		t.Errorf("expected token 'test-token', got %s", c.token)
	}
	if c.budget != "last-used" {
		t.Errorf("expected budget 'last-used', got %s", c.budget)
	}
}

func TestNewClient_Options(t *testing.T) {
	hc := &http.Client{}
	c := NewClient("tok", WithBaseURL("https://example.com/"), WithHTTPClient(hc), WithBudget("abc-123"))
	if c.baseURL != "https://example.com" {
		t.Errorf("expected trimmed base URL, got %s", c.baseURL)
	}
	if c.httpClient != hc {
		t.Error("expected custom http client")
	}
	if c.budget != "abc-123" {
		t.Errorf("expected budget 'abc-123', got %s", c.budget)
	}
}

func TestBudgetPath(t *testing.T) {
	c := NewClient("tok", WithBudget("budget-id"))
	got := c.budgetPath("accounts", "acc-1")
	want := "/budgets/budget-id/accounts/acc-1"
	if got != want {
		t.Errorf("budgetPath = %s, want %s", got, want)
	}
}

func TestAuthHeader(t *testing.T) {
	var gotAuth string
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer ts.Close()

	c := NewClient("my-secret-token", WithBaseURL(ts.URL))
	_ = c.get(context.Background(), "/test", nil, &json.RawMessage{})

	if gotAuth != "Bearer my-secret-token" {
		t.Errorf("Authorization = %q, want 'Bearer my-secret-token'", gotAuth)
	}
	if gotUA != userAgent {
		t.Errorf("User-Agent = %q, want %q", gotUA, userAgent)
	}
}

func TestGet_Success(t *testing.T) {
	type testData struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"name":"hello"}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	var result testData
	err := c.get(context.Background(), "/test", nil, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Data.Name != "hello" {
		t.Errorf("name = %q, want 'hello'", result.Data.Name)
	}
}

func TestPost_SendsJSON(t *testing.T) {
	var gotContentType string
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotMethod = r.Method
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	body := map[string]string{"key": "value"}
	_ = c.post(context.Background(), "/test", body, &json.RawMessage{})

	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want 'application/json'", gotContentType)
	}
}

func TestAPIError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"error":{"id":"404.2","name":"resource_not_found","detail":"Budget not found"}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	err := c.get(context.Background(), "/test", nil, &json.RawMessage{})
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("status = %d, want 404", apiErr.StatusCode)
	}
	if apiErr.Response.Name != "resource_not_found" {
		t.Errorf("name = %q, want 'resource_not_found'", apiErr.Response.Name)
	}
	if apiErr.Response.Detail != "Budget not found" {
		t.Errorf("detail = %q, want 'Budget not found'", apiErr.Response.Detail)
	}

	// Test Error() string
	errStr := apiErr.Error()
	if errStr == "" {
		t.Error("expected non-empty error string")
	}
}

func TestAPIError_NonJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("internal server error"))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	err := c.get(context.Background(), "/test", nil, &json.RawMessage{})
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 500 {
		t.Errorf("status = %d, want 500", apiErr.StatusCode)
	}
}

func TestDelete_Method(t *testing.T) {
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	_ = c.delete(context.Background(), "/test", &json.RawMessage{})

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
}

func TestPut_Method(t *testing.T) {
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	_ = c.put(context.Background(), "/test", map[string]string{"a": "b"}, &json.RawMessage{})

	if gotMethod != http.MethodPut {
		t.Errorf("method = %s, want PUT", gotMethod)
	}
}

func TestPatch_Method(t *testing.T) {
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	_ = c.patch(context.Background(), "/test", map[string]string{"a": "b"}, &json.RawMessage{})

	if gotMethod != http.MethodPatch {
		t.Errorf("method = %s, want PATCH", gotMethod)
	}
}

func TestGetBudgets_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/budgets" {
			t.Errorf("path = %s, want /budgets", r.URL.Path)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"budgets":[{"id":"b1","name":"My Budget"}]}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	budgets, err := c.GetBudgets(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(budgets) != 1 {
		t.Fatalf("expected 1 budget, got %d", len(budgets))
	}
	if budgets[0].ID != "b1" {
		t.Errorf("budget ID = %s, want b1", budgets[0].ID)
	}
	if budgets[0].Name != "My Budget" {
		t.Errorf("budget name = %s, want 'My Budget'", budgets[0].Name)
	}
}

func TestGetAccounts_WithServerKnowledge(t *testing.T) {
	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"accounts":[],"server_knowledge":42}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	sk := int64(10)
	_, newSK, err := c.GetAccounts(context.Background(), "budget-1", &sk)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newSK != 42 {
		t.Errorf("server_knowledge = %d, want 42", newSK)
	}
	if gotQuery != "last_knowledge_of_server=10" {
		t.Errorf("query = %s, want last_knowledge_of_server=10", gotQuery)
	}
}

func TestCreateTransaction_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"data":{"transaction":{"id":"txn-1","date":"2024-01-15","amount":-50000,"account_id":"acc-1","cleared":"uncleared","approved":false,"deleted":false,"account_name":"Checking","subtransactions":[]}}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	txn, err := c.CreateTransaction(context.Background(), "budget-1", SaveTransaction{
		AccountID: "acc-1",
		Date:      "2024-01-15",
		Amount:    -50000,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if txn.ID != "txn-1" {
		t.Errorf("txn ID = %s, want txn-1", txn.ID)
	}
	if txn.Amount != -50000 {
		t.Errorf("txn amount = %d, want -50000", txn.Amount)
	}
}

func TestGetTransaction_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		expected := "/budgets/b1/transactions/txn-1"
		if r.URL.Path != expected {
			t.Errorf("path = %s, want %s", r.URL.Path, expected)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"transaction":{"id":"txn-1","date":"2024-01-15","amount":-25000,"memo":"Test","cleared":"cleared","approved":true,"deleted":false,"account_id":"acc-1","account_name":"Checking","subtransactions":[]}}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	txn, err := c.GetTransaction(context.Background(), "b1", "txn-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if txn.ID != "txn-1" {
		t.Errorf("id = %s, want txn-1", txn.ID)
	}
	if txn.Memo == nil || *txn.Memo != "Test" {
		t.Errorf("memo = %v, want 'Test'", txn.Memo)
	}
}

func TestDeleteTransaction_Integration(t *testing.T) {
	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"transaction":{"id":"txn-1","deleted":true}}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	err := c.DeleteTransaction(context.Background(), "b1", "txn-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
	if gotPath != "/budgets/b1/transactions/txn-1" {
		t.Errorf("path = %s, want /budgets/b1/transactions/txn-1", gotPath)
	}
}

func TestGetCategories_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"category_groups":[{"id":"cg1","name":"Monthly Bills","hidden":false,"deleted":false,"categories":[{"id":"c1","category_group_id":"cg1","name":"Rent","hidden":false,"budgeted":100000,"activity":-100000,"balance":0,"deleted":false}]}],"server_knowledge":50}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	groups, sk, err := c.GetCategories(context.Background(), "b1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if groups[0].Name != "Monthly Bills" {
		t.Errorf("group name = %s, want 'Monthly Bills'", groups[0].Name)
	}
	if len(groups[0].Categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(groups[0].Categories))
	}
	if sk != 50 {
		t.Errorf("server_knowledge = %d, want 50", sk)
	}
}

func TestGetPayees_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"payees":[{"id":"p1","name":"Grocery Store","deleted":false}],"server_knowledge":30}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	payees, sk, err := c.GetPayees(context.Background(), "b1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(payees) != 1 {
		t.Fatalf("expected 1 payee, got %d", len(payees))
	}
	if payees[0].Name != "Grocery Store" {
		t.Errorf("payee name = %s, want 'Grocery Store'", payees[0].Name)
	}
	if sk != 30 {
		t.Errorf("server_knowledge = %d, want 30", sk)
	}
}

func TestGetMonths_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"months":[{"month":"2024-01-01","income":500000,"budgeted":400000,"activity":-350000,"to_be_budgeted":100000,"deleted":false}],"server_knowledge":20}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	months, sk, err := c.GetMonths(context.Background(), "b1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(months) != 1 {
		t.Fatalf("expected 1 month, got %d", len(months))
	}
	if months[0].Month != "2024-01-01" {
		t.Errorf("month = %s, want '2024-01-01'", months[0].Month)
	}
	if sk != 20 {
		t.Errorf("server_knowledge = %d, want 20", sk)
	}
}

func TestRateLimit_429Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(429)
		_, _ = w.Write([]byte(`{"error":{"id":"429","name":"too_many_requests","detail":"Too many requests"}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	err := c.get(context.Background(), "/test", nil, &json.RawMessage{})
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 429 {
		t.Errorf("status = %d, want 429", apiErr.StatusCode)
	}
	if apiErr.Response.Name != "too_many_requests" {
		t.Errorf("name = %s, want 'too_many_requests'", apiErr.Response.Name)
	}
}

func TestGetScheduledTransactions_Integration(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"data":{"scheduled_transactions":[{"id":"st1","date_first":"2024-01-01","date_next":"2024-02-01","frequency":"monthly","amount":-100000,"account_id":"acc-1","account_name":"Checking","deleted":false,"subtransactions":[]}],"server_knowledge":15}}`))
	}))
	defer ts.Close()

	c := NewClient("tok", WithBaseURL(ts.URL))
	txns, sk, err := c.GetScheduledTransactions(context.Background(), "b1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(txns) != 1 {
		t.Fatalf("expected 1 scheduled txn, got %d", len(txns))
	}
	if txns[0].Frequency != "monthly" {
		t.Errorf("frequency = %s, want 'monthly'", txns[0].Frequency)
	}
	if sk != 15 {
		t.Errorf("server_knowledge = %d, want 15", sk)
	}
}
