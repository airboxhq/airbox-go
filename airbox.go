// Package airbox is the Go SDK for the Airbox API: WhatsApp and Instagram messages through one REST API.
//
//	client := airbox.NewClient(os.Getenv("AIRBOX_API_KEY"))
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
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production API. AIRBOX_BASE_URL in the environment points the client elsewhere.
const DefaultBaseURL = "https://api.airboxhq.dev/v1"

// Version is the SDK's version, sent in the user agent.
const Version = "0.12.0"

// Client is the Airbox API client. Make it with NewClient, then call its resources: client.Messages.Send(...).
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
	// keyErr is set when the key is the wrong kind for this client, and every call answers it.
	keyErr error

	// Messages sends a message, or reads one back with its status.
	Messages *MessagesService
	// Templates lists your approved templates and sends one.
	Templates *TemplatesService
	// Media uploads a file to send by its id, and downloads one.
	Media *MediaService
	// Contacts lists and reads your contacts and their conversations, and records a customer's consent to be written to.
	Contacts *ContactsService
	// Channels lists your channels with their status, limits and rules.
	Channels *ChannelsService
	// ConnectLink makes, reads and closes the page where a client connects WhatsApp and Instagram. A live key only.
	ConnectLink *ConnectLinkService
	// Workspace reads the workspace the key works in and what is left before it goes live.
	Workspace *WorkspaceService
	// Test writes to your workspace as a customer. Only a test key may call it.
	Test *TestService
	// Webhooks verifies the events Airbox sends to your webhook address. It needs no API key.
	Webhooks *WebhooksService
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
// An account key, abx_acct_..., is for NewAccount: every call of a client made with one answers an *Error with the
// code "workspace_key_required" and sends nothing.
func NewClient(apiKey string, options ...ClientOption) *Client {
	c := newClient(apiKey, options)
	if strings.HasPrefix(apiKey, "abx_acct_") {
		c.keyErr = &Error{Code: "workspace_key_required", Message: "This is an account key. Use airbox.NewAccount for an account key."}
	}

	return c
}

func newClient(apiKey string, options []ClientOption) *Client {
	baseURL := os.Getenv("AIRBOX_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	c := &Client{apiKey: apiKey, baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 30 * time.Second}}
	for _, option := range options {
		option(c)
	}
	c.Messages = &MessagesService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Media = &MediaService{client: c}
	c.Contacts = &ContactsService{client: c}
	c.Channels = &ChannelsService{client: c}
	c.ConnectLink = &ConnectLinkService{client: c}
	c.Workspace = &WorkspaceService{client: c}
	c.Test = &TestService{client: c}
	c.Webhooks = &WebhooksService{client: c}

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

// call sends one request and returns the body of a success. A refusal becomes an *Error.
// contentType is empty when there is no body, accept is "application/json" unless a file is expected.
func (c *Client) call(ctx context.Context, method, path, contentType, accept string, payload io.Reader, options ...RequestOption) ([]byte, error) {
	if c.keyErr != nil {
		return nil, c.keyErr
	}

	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, payload)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", "airbox-go/"+Version)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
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

	if response.StatusCode < 400 {
		return raw, nil
	}

	var data map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &data)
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

func (c *Client) do(ctx context.Context, method, path string, body any, options ...RequestOption) (map[string]any, error) {
	var data map[string]any
	if err := c.doInto(ctx, method, path, body, &data, options...); err != nil {
		return nil, err
	}

	return data, nil
}

// doInto sends a JSON body, if any, and decodes the JSON answer into out. Unknown keys are ignored.
func (c *Client) doInto(ctx context.Context, method, path string, body any, out any, options ...RequestOption) error {
	var payload io.Reader
	contentType := ""
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(encoded)
		contentType = "application/json"
	}

	raw, err := c.call(ctx, method, path, contentType, "application/json", payload, options...)
	if err != nil {
		return err
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, out)
	}

	return nil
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

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func (s *MessagesService) sendTyped(ctx context.Context, params *SendMessageParams, options []RequestOption) (map[string]any, error) {
	return s.Send(ctx, params, options...)
}

// SendText sends a text message. An empty Channel means "auto": the channel the customer last wrote on.
func (s *MessagesService) SendText(ctx context.Context, params SendTextParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "text",
		Text:    &Text{Body: params.Body},
	}, options)
}

// SendImage sends an image by URL or MediaID, with an optional Caption.
func (s *MessagesService) SendImage(ctx context.Context, params SendImageParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "image",
		Image:   &Image{URL: params.URL, MediaID: params.MediaID, Caption: params.Caption},
	}, options)
}

// SendVideo sends a video by URL or MediaID, with an optional Caption.
func (s *MessagesService) SendVideo(ctx context.Context, params SendVideoParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "video",
		Video:   &Image{URL: params.URL, MediaID: params.MediaID, Caption: params.Caption},
	}, options)
}

// SendAudio sends an audio file by URL or MediaID.
func (s *MessagesService) SendAudio(ctx context.Context, params SendAudioParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "audio",
		Audio:   &Voice{URL: params.URL, MediaID: params.MediaID},
	}, options)
}

// SendVoice sends a voice message by URL or MediaID.
func (s *MessagesService) SendVoice(ctx context.Context, params SendVoiceParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "voice",
		Voice:   &Voice{URL: params.URL, MediaID: params.MediaID},
	}, options)
}

// SendDocument sends a document by URL or MediaID, with the Filename the customer sees and an optional Caption.
func (s *MessagesService) SendDocument(ctx context.Context, params SendDocumentParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:       params.To,
		Channel:  orDefault(params.Channel, "auto"),
		Type:     "document",
		Document: &Document{URL: params.URL, MediaID: params.MediaID, Filename: params.Filename, Caption: params.Caption},
	}, options)
}

// SendButtons sends a text with 1 to 3 reply buttons. A tap comes back in message.received as ButtonReply.
func (s *MessagesService) SendButtons(ctx context.Context, params SendButtonsParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "buttons",
		Buttons: &Buttons{Header: params.Header, Body: params.Body, Footer: params.Footer, Options: params.Options},
	}, options)
}

// SendList sends a list that opens from its Button, up to 10 rows in all. A choice comes back as ListReply.
// WhatsApp only.
func (s *MessagesService) SendList(ctx context.Context, params SendListParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:      params.To,
		Channel: orDefault(params.Channel, "auto"),
		Type:    "list",
		List:    &List{Header: params.Header, Body: params.Body, Footer: params.Footer, Button: params.Button, Sections: params.Sections},
	}, options)
}

// SendLocation sends a point on the map, with an optional Name and Address. WhatsApp only.
func (s *MessagesService) SendLocation(ctx context.Context, params SendLocationParams, options ...RequestOption) (map[string]any, error) {
	return s.sendTyped(ctx, &SendMessageParams{
		To:       params.To,
		Channel:  orDefault(params.Channel, "auto"),
		Type:     "location",
		Location: &Location{Latitude: params.Latitude, Longitude: params.Longitude, Name: params.Name, Address: params.Address},
	}, options)
}

// TemplatesService lists your approved WhatsApp templates and sends one.
type TemplatesService struct {
	client *Client
}

// List returns the approved templates.
func (s *TemplatesService) List(ctx context.Context) ([]Template, error) {
	var answer struct {
		Data []Template `json:"data"`
	}
	if err := s.client.doInto(ctx, http.MethodGet, "/templates", nil, &answer); err != nil {
		return nil, err
	}
	if answer.Data == nil {
		answer.Data = []Template{}
	}

	return answer.Data, nil
}

// Send sends the template called name. An empty Channel means "whatsapp".
// Parameters is a []string for positional placeholders or a map[string]string for named ones.
func (s *TemplatesService) Send(ctx context.Context, name string, params SendTemplateParams, options ...RequestOption) (map[string]any, error) {
	body := struct {
		To       string `json:"to"`
		Channel  string `json:"channel"`
		Type     string `json:"type"`
		Template struct {
			Name       string `json:"name"`
			Language   string `json:"language"`
			Parameters any    `json:"parameters,omitempty"`
		} `json:"template"`
	}{To: params.To, Channel: orDefault(params.Channel, "whatsapp"), Type: "template"}
	body.Template.Name = name
	body.Template.Language = params.Language
	body.Template.Parameters = params.Parameters

	return s.client.do(ctx, http.MethodPost, "/messages", body, options...)
}

// MediaService uploads files to send by their id, and downloads them.
type MediaService struct {
	client *Client
}

// Upload sends the file in r. An empty Channel means "whatsapp", an empty Filename "file",
// an empty ContentType "application/octet-stream".
func (s *MediaService) Upload(ctx context.Context, r io.Reader, params UploadParams) (*Media, error) {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, escapeQuotes(orDefault(params.Filename, "file"))))
	header.Set("Content-Type", orDefault(params.ContentType, "application/octet-stream"))
	part, err := writer.CreatePart(header)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, r); err != nil {
		return nil, err
	}
	if err := writer.WriteField("channel", orDefault(params.Channel, "whatsapp")); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	raw, err := s.client.call(ctx, http.MethodPost, "/media", writer.FormDataContentType(), "application/json", &buffer)
	if err != nil {
		return nil, err
	}

	media := &Media{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, media)
	}

	return media, nil
}

// Download returns the bytes of the file with this id.
func (s *MediaService) Download(ctx context.Context, id string) ([]byte, error) {
	return s.client.call(ctx, http.MethodGet, "/media/"+url.PathEscape(id), "", "*/*", nil)
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func escapeQuotes(value string) string {
	return quoteEscaper.Replace(value)
}

// ContactsService lists and reads your contacts and their conversations, and records whether a customer agreed to be written to.
type ContactsService struct {
	client *Client
}

// pageQuery is the query string of a list call. Values left empty are not sent.
func pageQuery(phone string, limit int, after string) string {
	query := url.Values{}
	if phone != "" {
		query.Set("phone", phone)
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if after != "" {
		query.Set("after", after)
	}
	if len(query) == 0 {
		return ""
	}

	return "?" + query.Encode()
}

// List returns a page of contacts, optionally only the one with this Phone (E.164, the + is optional).
// Pass the ID of the last contact as After to read the next page.
func (s *ContactsService) List(ctx context.Context, params ListContactsParams) (*ContactPage, error) {
	page := &ContactPage{}
	if err := s.client.doInto(ctx, http.MethodGet, "/contacts"+pageQuery(params.Phone, params.Limit, params.After), nil, page); err != nil {
		return nil, err
	}
	if page.Data == nil {
		page.Data = []Contact{}
	}

	return page, nil
}

// Get reads a contact by its id.
func (s *ContactsService) Get(ctx context.Context, id string) (*Contact, error) {
	contact := &Contact{}
	if err := s.client.doInto(ctx, http.MethodGet, "/contacts/"+url.PathEscape(id), nil, contact); err != nil {
		return nil, err
	}

	return contact, nil
}

// ListMessages returns a page of the conversation with a contact, newest first.
// Pass the ID of the last message as After to read the next page.
func (s *ContactsService) ListMessages(ctx context.Context, id string, params ListMessagesParams) (*ConversationPage, error) {
	page := &ConversationPage{}
	if err := s.client.doInto(ctx, http.MethodGet, "/contacts/"+url.PathEscape(id)+"/messages"+pageQuery("", params.Limit, params.After), nil, page); err != nil {
		return nil, err
	}
	if page.Data == nil {
		page.Data = []ConversationMessage{}
	}

	return page, nil
}

// GrantConsent records the customer's consent. phone is in E.164, such as "+77011234567".
func (s *ContactsService) GrantConsent(ctx context.Context, phone string) (*Consent, error) {
	return s.consent(ctx, http.MethodPost, phone)
}

// WithdrawConsent records that the customer withdrew consent.
func (s *ContactsService) WithdrawConsent(ctx context.Context, phone string) (*Consent, error) {
	return s.consent(ctx, http.MethodDelete, phone)
}

func (s *ContactsService) consent(ctx context.Context, method, phone string) (*Consent, error) {
	consent := &Consent{}
	if err := s.client.doInto(ctx, method, "/contacts/"+strings.ReplaceAll(url.PathEscape(phone), "+", "%2B")+"/consent", nil, consent); err != nil {
		return nil, err
	}

	return consent, nil
}

// ChannelsService lists your channels.
type ChannelsService struct {
	client *Client
}

// List returns your channels with their status, limits and rules.
func (s *ChannelsService) List(ctx context.Context) ([]Channel, error) {
	var answer struct {
		Data []Channel `json:"data"`
	}
	if err := s.client.doInto(ctx, http.MethodGet, "/channels", nil, &answer); err != nil {
		return nil, err
	}
	if answer.Data == nil {
		answer.Data = []Channel{}
	}

	return answer.Data, nil
}

// ConnectLinkService makes, reads and closes the connect link of the workspace.
type ConnectLinkService struct {
	client *Client
}

// Create makes the link for a client to connect WhatsApp and Instagram, and replaces the open one. A live key only.
// The same idempotency key within 24 hours returns the first link.
func (s *ConnectLinkService) Create(ctx context.Context, params ConnectLinkParams, options ...RequestOption) (*ConnectLink, error) {
	return createConnectLink(ctx, s.client, "/connect_link", params, options)
}

// Get reads the open link with the channels already connected through it. It is a "not_found" error when none is open.
func (s *ConnectLinkService) Get(ctx context.Context) (*ConnectLink, error) {
	return getConnectLink(ctx, s.client, "/connect_link")
}

// Revoke closes the open link. Channels already connected stay. Asking again changes nothing.
func (s *ConnectLinkService) Revoke(ctx context.Context) error {
	_, err := s.client.call(ctx, http.MethodDelete, "/connect_link", "", "application/json", nil)

	return err
}

func createConnectLink(ctx context.Context, c *Client, path string, params ConnectLinkParams, options []RequestOption) (*ConnectLink, error) {
	link := &ConnectLink{}
	if err := c.doInto(ctx, http.MethodPost, path, params, link, options...); err != nil {
		return nil, err
	}

	return link, nil
}

func getConnectLink(ctx context.Context, c *Client, path string) (*ConnectLink, error) {
	link := &ConnectLink{}
	if err := c.doInto(ctx, http.MethodGet, path, nil, link); err != nil {
		return nil, err
	}

	return link, nil
}

// WorkspaceService reads the workspace the key works in.
type WorkspaceService struct {
	client *Client
}

// Get reads the workspace and the steps left before it goes live.
func (s *WorkspaceService) Get(ctx context.Context) (*CurrentWorkspace, error) {
	current := &CurrentWorkspace{}
	if err := s.client.doInto(ctx, http.MethodGet, "/workspace", nil, current); err != nil {
		return nil, err
	}
	if current.ToGoLive == nil {
		current.ToGoLive = []GoLiveStep{}
	}

	return current, nil
}

// TestService writes to your workspace as a made-up customer.
type TestService struct {
	client *Client
}

// Inbound writes a message as a customer. Only a test key may call it, otherwise the API answers "test_key_required".
func (s *TestService) Inbound(ctx context.Context, params InboundParams) (*InboundMessage, error) {
	body := struct {
		From        string        `json:"from"`
		Text        *Text         `json:"text,omitempty"`
		Name        string        `json:"name,omitempty"`
		Type        string        `json:"type,omitempty"`
		Caption     string        `json:"caption,omitempty"`
		Location    *Location     `json:"location,omitempty"`
		ButtonReply *ButtonOption `json:"button_reply,omitempty"`
		ListReply   *ListRow      `json:"list_reply,omitempty"`
		ReplyTo     *ReplyTo      `json:"reply_to,omitempty"`
	}{From: params.From, Name: params.Name, Type: params.Type, Caption: params.Caption, Location: params.Location, ButtonReply: params.ButtonReply, ListReply: params.ListReply, ReplyTo: params.ReplyTo}
	if params.Text != "" || params.Type == "" {
		body.Text = &Text{Body: params.Text}
	}

	message := &InboundMessage{}
	if err := s.client.doInto(ctx, http.MethodPost, "/test/inbound", body, message); err != nil {
		return nil, err
	}

	return message, nil
}

// Reaction writes a reaction as a customer to a message they wrote or one you sent. Only a test key may call it.
func (s *TestService) Reaction(ctx context.Context, params ReactionParams) (*Reaction, error) {
	type reaction struct {
		MessageID string  `json:"message_id"`
		Emoji     *string `json:"emoji,omitempty"`
		Action    string  `json:"action,omitempty"`
	}
	body := struct {
		From     string   `json:"from"`
		Type     string   `json:"type"`
		Reaction reaction `json:"reaction"`
	}{From: params.From, Type: "reaction", Reaction: reaction{MessageID: params.MessageID, Action: params.Action}}
	if params.Emoji != "" {
		body.Reaction.Emoji = &params.Emoji
	}

	result := &Reaction{}
	if err := s.client.doInto(ctx, http.MethodPost, "/test/inbound", body, result); err != nil {
		return nil, err
	}

	return result, nil
}

// Edit writes an edit as a customer of a text message they wrote. Only a test key may call it.
func (s *TestService) Edit(ctx context.Context, params EditParams) (*Edit, error) {
	type edit struct {
		MessageID string `json:"message_id"`
		Text      string `json:"text"`
	}
	body := struct {
		From string `json:"from"`
		Type string `json:"type"`
		Edit edit   `json:"edit"`
	}{From: params.From, Type: "edit", Edit: edit{MessageID: params.MessageID, Text: params.Text}}

	result := &Edit{}
	if err := s.client.doInto(ctx, http.MethodPost, "/test/inbound", body, result); err != nil {
		return nil, err
	}

	return result, nil
}
