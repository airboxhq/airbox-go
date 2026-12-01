// Package airbox is the Go SDK for the Airbox API: WhatsApp and Instagram messages through one REST API.
//
//	client := airbox.NewClient(os.Getenv("WHATSAPP_API_KEY"))
//
//	data, err := client.Messages.Send(context.Background(), &airbox.SendMessageParams{
//		To:      "+77011234567",
//		Channel: "whatsapp",
//		Type:    "text",
//		Text:    &airbox.Text{Body: "Your order is ready"},
//	}, airbox.WithIdempotencyKey("order-1042"))
package airbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// DefaultBaseURL is the production API. AIRBOX_BASE_URL in the environment points the client elsewhere.
const DefaultBaseURL = "https://crm.fintelligence.kz/api/v1"

// Version is the SDK's version, sent in the user agent.
const Version = "0.1.0"

// Client is the Airbox API client. Make it with NewClient, then call its resources: client.Messages.Send(...).
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client

	// Messages sends a message, or reads one back with its status.
	Messages *MessagesService
}

// ClientOption changes a new client.
type ClientOption func(*Client)

// WithBaseURL points the client at another API address, such as a staging one.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient uses your own http.Client, for custom timeouts, proxies or certificates.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) { c.http = httpClient }
}

// NewClient makes a client for your API key. A test key sends to the simulator, a live key to your connected channels.
func NewClient(apiKey string, options ...ClientOption) *Client {
	baseURL := os.Getenv("AIRBOX_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	c := &Client{apiKey: apiKey, baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 30 * time.Second}}
	for _, option := range options {
		option(c)
	}
	c.Messages = &MessagesService{client: c}

	return c
}

// Error is a request the API refused, or one that never reached it.
type Error struct {
	// Status is the HTTP status, 0 when no answer came.
	Status int
	// Code is the API's own code, such as "outside_window".
	Code    string
	Message string
	// RequestID is what to quote to support.
	RequestID string
	// MessageID is the refused message, when the refusal names one.
	MessageID string
}

func (e *Error) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.RequestID)
	}

	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// RequestOption changes one request.
type RequestOption func(*http.Request)

// WithIdempotencyKey sends at most once for the same key: repeating it returns the first answer.
func WithIdempotencyKey(key string) RequestOption {
	return func(r *http.Request) { r.Header.Set("Idempotency-Key", key) }
}

func (c *Client) do(ctx context.Context, method, path string, body any, options ...RequestOption) (map[string]any, error) {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, payload)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "airbox-go/"+Version)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for _, option := range options {
		option(request)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, &Error{Code: "network_error", Message: err.Error()}
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	var data map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &data)
	}

	if response.StatusCode < 400 {
		return data, nil
	}

	refusal := &Error{Status: response.StatusCode, Code: fmt.Sprintf("http_%d", response.StatusCode), Message: "The request failed."}
	if details, ok := data["error"].(map[string]any); ok {
		if code, ok := details["code"].(string); ok {
			refusal.Code = code
		}
		if message, ok := details["message"].(string); ok {
			refusal.Message = message
		}
		refusal.RequestID, _ = details["request_id"].(string)
		refusal.MessageID, _ = details["message_id"].(string)
	}

	return nil, refusal
}

// MessagesService sends a message to a customer on WhatsApp or Instagram, and reads one back with its status.
type MessagesService struct {
	client *Client
}

// Send sends a text, a template, an image or a voice message.
func (s *MessagesService) Send(ctx context.Context, params *SendMessageParams, options ...RequestOption) (map[string]any, error) {
	return s.client.do(ctx, http.MethodPost, "/messages", params, options...)
}

// Get reads a message by its id, with its current status.
func (s *MessagesService) Get(ctx context.Context, id string) (map[string]any, error) {
	return s.client.do(ctx, http.MethodGet, "/messages/"+url.PathEscape(id), nil)
}
