package airbox

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const linkJSON = `{"url":"https://connect.test/c/abc","expires_at":"2026-12-26T10:00:00+00:00","connected_channels":["whatsapp"],"created_at":"2026-12-19T10:00:00+00:00"}`

func account(t *testing.T, status int, answer string) (*Account, *seen) {
	t.Helper()
	baseURL, got := serve(t, status, "application/json", answer)

	return NewAccount("abx_acct_1", WithBaseURL(baseURL)), got
}

func checkAccount(t *testing.T, got *seen, method, rawPath string) {
	t.Helper()
	if got.method != method || got.rawPath != rawPath {
		t.Errorf("request %s %s, want %s %s", got.method, got.rawPath, method, rawPath)
	}
	if got.auth != "Bearer abx_acct_1" || got.agent != "airbox-go/0.11.0" || got.accept != "application/json" {
		t.Errorf("headers %+v", got)
	}
}

func TestConnectLinkCreate(t *testing.T) {
	c, got := server(t, 201, "application/json", linkJSON)
	link, err := c.ConnectLink.Create(context.Background(), ConnectLinkParams{
		Language: "ru",
		Phone:    &ConnectLinkPhone{DisplayName: "Smile", Category: "HEALTH", Description: "Dental clinic"},
		Business: &ConnectLinkBusiness{Name: "Smile LLP", Email: "a@b.kz", Website: "https://b.kz", Country: "KZ"},
	}, WithIdempotencyKey("client-1042"))
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/connect_link")
	if got.idem != "client-1042" || got.contentType != "application/json" {
		t.Errorf("headers %+v", got)
	}
	want := `{"language":"ru","phone":{"display_name":"Smile","category":"HEALTH","description":"Dental clinic"},"business":{"name":"Smile LLP","email":"a@b.kz","website":"https://b.kz","country":"KZ"}}`
	if string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if link.URL != "https://connect.test/c/abc" || link.ExpiresAt != "2026-12-26T10:00:00+00:00" || len(link.ConnectedChannels) != 1 || link.ConnectedChannels[0] != "whatsapp" || link.CreatedAt == "" {
		t.Errorf("%+v", link)
	}
}

func TestConnectLinkCreateWithNoParamsSendsAnEmptyBody(t *testing.T) {
	c, got := server(t, 201, "application/json", linkJSON)
	if _, err := c.ConnectLink.Create(context.Background(), ConnectLinkParams{}); err != nil {
		t.Fatal(err)
	}
	if string(got.body) != "{}" || got.idem != "" {
		t.Errorf("body %s idem %q", got.body, got.idem)
	}
}

func TestConnectLinkGetAndRevoke(t *testing.T) {
	c, got := server(t, 200, "application/json", linkJSON)
	link, err := c.ConnectLink.Get(context.Background())
	if err != nil || link.URL == "" {
		t.Fatal(link, err)
	}
	checkCommon(t, got, "GET", "/connect_link")
	if got.contentType != "" {
		t.Errorf("content type %q", got.contentType)
	}

	c, got = server(t, 204, "application/json", "")
	if err := c.ConnectLink.Revoke(context.Background()); err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "DELETE", "/connect_link")
}

func TestConnectLinkGetNotFound(t *testing.T) {
	c, _ := server(t, 404, "application/json", `{"error":{"code":"not_found","message":"No open link.","request_id":"req_4"}}`)
	_, err := c.ConnectLink.Get(context.Background())
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Code != "not_found" || refusal.Status != 404 || refusal.RequestID != "req_4" {
		t.Fatal(err)
	}
}

func TestWorkspaceGet(t *testing.T) {
	c, got := server(t, 200, "application/json", `{"workspace":{"id":"w1","name":"Smile Clinic"},"claim_by":null,"live":false,"to_go_live":[{"step":"webhook","by":"person","done":true,"title":"Set your webhook","description":"Set it.","page":"Webhook","url":"https://app.test/webhook"},{"step":"claim","by":"agent","done":false,"title":"Claim","description":"Start it.","endpoint":"https://api.test/v1/claim"}]}`)
	current, err := c.Workspace.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/workspace")
	steps := current.ToGoLive
	if current.Workspace.ID != "w1" || current.Workspace.Name != "Smile Clinic" || current.ClaimBy != nil || current.Live || len(steps) != 2 ||
		steps[0].Step != "webhook" || !steps[0].Done || *steps[0].URL != "https://app.test/webhook" || steps[0].Page != "Webhook" ||
		steps[1].By != "agent" || *steps[1].Endpoint != "https://api.test/v1/claim" || steps[1].URL != nil {
		t.Errorf("%+v", current)
	}
}

func TestWorkspaceClientRefusesAnAccountKey(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	t.Cleanup(srv.Close)

	c := NewClient("abx_acct_1", WithBaseURL(srv.URL))
	_, err := c.Workspace.Get(context.Background())
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Code != "workspace_key_required" || !strings.Contains(refusal.Message, "Use airbox.NewAccount for an account key") {
		t.Fatal(err)
	}
	if called {
		t.Error("a request was sent")
	}
}

func TestAccountGet(t *testing.T) {
	a, got := account(t, 200, `{"id":"a1","name":"Zerno","created_at":"2026-10-09T09:30:00+00:00","workspaces":2,"webhook":{"url":null,"events":["message.received"]}}`)
	info, err := a.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	checkAccount(t, got, "GET", "/account")
	if info.ID != "a1" || info.Name != "Zerno" || info.Workspaces != 2 || info.Webhook.URL != nil || info.Webhook.Events[0] != "message.received" || info.Balance != nil {
		t.Errorf("%+v", info)
	}
}

func TestAccountGetReadsTheBalanceWhenThereIsOne(t *testing.T) {
	a, _ := account(t, 200, `{"id":"a1","name":"Zerno","created_at":"2026-10-09T09:30:00+00:00","workspaces":2,"webhook":{"url":null,"events":[]},"balance":{"amount":1250000,"currency":"KZT"}}`)
	info, err := a.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.Balance == nil || info.Balance.Amount != 1250000 || info.Balance.Currency != "KZT" {
		t.Errorf("%+v", info.Balance)
	}
}

func TestAccountWorkspacesListAndGet(t *testing.T) {
	a, got := account(t, 200, `{"data":[{"id":"w1","name":"Smile","live":false,"to_go_live":[{"step":"webhook","by":"person","done":true,"title":"t","description":"d"}]}]}`)
	list, err := a.Workspaces.List(context.Background())
	if err != nil || len(list) != 1 || list[0].ID != "w1" || list[0].ToGoLive[0].Step != "webhook" {
		t.Fatal(list, err)
	}
	checkAccount(t, got, "GET", "/account/workspaces")

	a, got = account(t, 200, `{"id":"a/b","name":"Smile","live":true,"to_go_live":[],"channels":[{"channel":"whatsapp","status":"connected"}]}`)
	detail, err := a.Workspaces.Get(context.Background(), "a/b")
	if err != nil || !detail.Live || detail.ID != "a/b" || len(detail.Channels) != 1 || detail.Channels[0].Status != "connected" {
		t.Fatal(detail, err)
	}
	checkAccount(t, got, "GET", "/account/workspaces/a%2Fb")
}

func TestAccountWorkspacesCreateShowsTheKeysOnce(t *testing.T) {
	a, got := account(t, 201, `{"id":"w1","name":"Smile","live":false,"to_go_live":[],"keys":{"live":{"id":"k1","name":"live","mode":"live","key":"abx_live_secret","created_at":"2026-12-19T10:00:00+00:00"},"test":{"id":"k2","name":"test","mode":"test","key":"abx_test_secret","created_at":"2026-12-19T10:00:00+00:00"}}}`)
	created, err := a.Workspaces.Create(context.Background(), "Smile", WithIdempotencyKey("client-1042"))
	if err != nil {
		t.Fatal(err)
	}
	checkAccount(t, got, "POST", "/account/workspaces")
	if got.idem != "client-1042" || got.contentType != "application/json" || string(got.body) != `{"name":"Smile"}` {
		t.Errorf("headers %+v body %s", got, got.body)
	}
	if created.Keys == nil || created.Keys.Live.Key != "abx_live_secret" || created.Keys.Test.Mode != "test" || created.ID != "w1" {
		t.Errorf("%+v", created)
	}

	a, _ = account(t, 201, `{"id":"w1","name":"Smile","live":false,"to_go_live":[]}`)
	replayed, err := a.Workspaces.Create(context.Background(), "Smile", WithIdempotencyKey("client-1042"))
	if err != nil || replayed.Keys != nil || replayed.ID != "w1" {
		t.Fatal(replayed, err)
	}

	a, _ = account(t, 201, `{"id":"w1","name":"Smile","live":false,"to_go_live":[],"keys":null}`)
	replayed, err = a.Workspaces.Create(context.Background(), "Smile")
	if err != nil || replayed.Keys != nil {
		t.Fatal(replayed, err)
	}
}

func TestAccountConnectLink(t *testing.T) {
	a, got := account(t, 201, linkJSON)
	link, err := a.ConnectLink.Create(context.Background(), "w/1", ConnectLinkParams{Language: "en", Phone: &ConnectLinkPhone{DisplayName: "Smile", Category: "HEALTH", Description: "Clinic"}}, WithIdempotencyKey("k9"))
	if err != nil {
		t.Fatal(err)
	}
	checkAccount(t, got, "POST", "/account/workspaces/w%2F1/connect_link")
	if got.idem != "k9" || string(got.body) != `{"language":"en","phone":{"display_name":"Smile","category":"HEALTH","description":"Clinic"}}` {
		t.Errorf("idem %q body %s", got.idem, got.body)
	}
	if link.ExpiresAt != "2026-12-26T10:00:00+00:00" {
		t.Errorf("%+v", link)
	}

	a, got = account(t, 200, linkJSON)
	if _, err := a.ConnectLink.Get(context.Background(), "w/1"); err != nil {
		t.Fatal(err)
	}
	checkAccount(t, got, "GET", "/account/workspaces/w%2F1/connect_link")

	a, got = account(t, 204, "")
	if err := a.ConnectLink.Revoke(context.Background(), "w/1"); err != nil {
		t.Fatal(err)
	}
	checkAccount(t, got, "DELETE", "/account/workspaces/w%2F1/connect_link")
}

func TestNewAccountRefusesWorkspaceKeysAndAMissingKey(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	t.Cleanup(srv.Close)

	for key, want := range map[string]string{
		"abx_live_1": "account_key_required|Use airbox.NewClient for a workspace key",
		"abx_test_1": "account_key_required|Use airbox.NewClient for a workspace key",
		"":           "unauthenticated|An account key is required",
	} {
		code, text, _ := strings.Cut(want, "|")
		a := NewAccount(key, WithBaseURL(srv.URL))
		_, err := a.Get(context.Background())
		var refusal *Error
		if !errors.As(err, &refusal) || refusal.Code != code || !strings.Contains(refusal.Message, text) {
			t.Errorf("%q: %v", key, err)
		}
		if err := a.ConnectLink.Revoke(context.Background(), "w1"); err == nil {
			t.Errorf("%q: revoke went through", key)
		}
	}
	if called {
		t.Error("a request was sent")
	}
}

func TestWrongKeyCodesAreReadable(t *testing.T) {
	a, _ := account(t, 403, `{"error":{"code":"workspace_key_required","message":"Use a workspace key.","request_id":"req_3"}}`)
	_, err := a.Get(context.Background())
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Code != "workspace_key_required" || refusal.Status != 403 || refusal.RequestID != "req_3" {
		t.Fatal(err)
	}

	c, _ := server(t, 403, "application/json", `{"error":{"code":"account_key_required","message":"Use an account key.","request_id":"req_2"}}`)
	_, err = c.Workspace.Get(context.Background())
	if !errors.As(err, &refusal) || refusal.Code != "account_key_required" || refusal.Status != 403 {
		t.Fatal(err)
	}
}
