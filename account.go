package airbox

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// Account is the Airbox account client. Make it with NewAccount and an account key, abx_acct_..., to set up
// workspaces and their connect links. It sends no messages: use a Client with a workspace key for that.
type Account struct {
	client *Client

	// Workspaces lists, reads and makes the account's workspaces.
	Workspaces *AccountWorkspacesService
	// ConnectLink makes, reads and closes the connect link of one of the account's workspaces.
	ConnectLink *AccountConnectLinkService
}

// NewAccount makes a client for your account key. It takes the same options as NewClient.
// A workspace key, abx_live_ or abx_test_, and an empty key are refused: every call answers an *Error with the code
// "unauthenticated" for an empty key or "account_key_required" for a workspace key, and sends nothing. Read the key from AIRBOX_ACCOUNT_KEY, as in os.Getenv("AIRBOX_ACCOUNT_KEY").
func NewAccount(apiKey string, options ...ClientOption) *Account {
	c := newClient(apiKey, options)
	switch {
	case apiKey == "":
		c.keyErr = &Error{Code: "unauthenticated", Message: "An account key is required."}
	case strings.HasPrefix(apiKey, "abx_live_"), strings.HasPrefix(apiKey, "abx_test_"):
		c.keyErr = &Error{Code: "account_key_required", Message: "This is a workspace key. Use airbox.NewClient for a workspace key."}
	}

	return &Account{
		client:      c,
		Workspaces:  &AccountWorkspacesService{client: c},
		ConnectLink: &AccountConnectLinkService{client: c},
	}
}

// Get reads the account: its id, name, how many workspaces it runs on the API plan and its webhook.
func (a *Account) Get(ctx context.Context) (*AccountInfo, error) {
	info := &AccountInfo{}
	if err := a.client.doInto(ctx, http.MethodGet, "/account", nil, info); err != nil {
		return nil, err
	}

	return info, nil
}

// AccountWorkspacesService lists, reads and makes the workspaces of the account.
type AccountWorkspacesService struct {
	client *Client
}

// List returns every workspace of the account with what is left before it goes live.
func (s *AccountWorkspacesService) List(ctx context.Context) ([]WorkspaceState, error) {
	var answer struct {
		Data []WorkspaceState `json:"data"`
	}
	if err := s.client.doInto(ctx, http.MethodGet, "/account/workspaces", nil, &answer); err != nil {
		return nil, err
	}
	if answer.Data == nil {
		answer.Data = []WorkspaceState{}
	}

	return answer.Data, nil
}

// Get reads one workspace with its channels. It is a "workspace_not_found" error for any other workspace.
func (s *AccountWorkspacesService) Get(ctx context.Context, id string) (*WorkspaceDetail, error) {
	detail := &WorkspaceDetail{}
	if err := s.client.doInto(ctx, http.MethodGet, "/account/workspaces/"+url.PathEscape(id), nil, detail); err != nil {
		return nil, err
	}

	return detail, nil
}

// Create makes a workspace for a new client. Its Keys hold the live and test keys, shown this once. Send
// WithIdempotencyKey: a retry with the same key and name makes no second workspace and returns it with Keys nil, so
// keep the keys from the first answer.
func (s *AccountWorkspacesService) Create(ctx context.Context, name string, options ...RequestOption) (*CreatedWorkspace, error) {
	created := &CreatedWorkspace{}
	body := struct {
		Name string `json:"name"`
	}{Name: name}
	if err := s.client.doInto(ctx, http.MethodPost, "/account/workspaces", body, created, options...); err != nil {
		return nil, err
	}

	return created, nil
}

// AccountConnectLinkService makes, reads and closes the connect link of a workspace of the account.
// No live key is needed first.
type AccountConnectLinkService struct {
	client *Client
}

func connectLinkPath(workspaceID string) string {
	return "/account/workspaces/" + url.PathEscape(workspaceID) + "/connect_link"
}

// Create makes the workspace's link and replaces the open one, with the params of ConnectLinkService.Create.
func (s *AccountConnectLinkService) Create(ctx context.Context, workspaceID string, params ConnectLinkParams, options ...RequestOption) (*ConnectLink, error) {
	return createConnectLink(ctx, s.client, connectLinkPath(workspaceID), params, options)
}

// Get reads the workspace's open link. It is a "not_found" error when none is open.
func (s *AccountConnectLinkService) Get(ctx context.Context, workspaceID string) (*ConnectLink, error) {
	return getConnectLink(ctx, s.client, connectLinkPath(workspaceID))
}

// Revoke closes the workspace's open link. Asking again changes nothing.
func (s *AccountConnectLinkService) Revoke(ctx context.Context, workspaceID string) error {
	_, err := s.client.call(ctx, http.MethodDelete, connectLinkPath(workspaceID), "", "application/json", nil)

	return err
}
