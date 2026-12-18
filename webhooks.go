package airbox

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultWebhookTolerance is how far the webhook-timestamp may sit from your clock, in either direction.
const DefaultWebhookTolerance = 300 * time.Second

// Webhook event types.
const (
	EventMessageReceived = "message.received"
	EventMessageReaction = "message.reaction"
	EventMessageEdited   = "message.edited"
	EventMessageStatus   = "message.status"
	EventMessageRefused  = "message.refused"
	EventChannelUpdated  = "channel.updated"
	EventWebhookTest     = "webhook.test"
)

// WebhookVerificationError is an event that is not from Airbox, or not fresh: a header is missing, the timestamp is
// stale, no signature matches or the body is not JSON. Answer 400 on it.
type WebhookVerificationError struct {
	Message string
}

func (e *WebhookVerificationError) Error() string {
	return "webhook verification failed: " + e.Message
}

// WebhookConfigError is a missing or malformed signing secret. It is your setup, not the sender, so answer 500 on it.
type WebhookConfigError struct {
	Message string
}

func (e *WebhookConfigError) Error() string {
	return e.Message
}

// Mode says whether an event is test or live.
type Mode string

// The modes of an event: ModeTest for the simulator and the test event, ModeLive for real channels.
const (
	ModeTest Mode = "test"
	ModeLive Mode = "live"
)

// Workspace is the workspace an event belongs to.
type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WebhookTest is the data of a webhook.test event.
type WebhookTest struct {
	Message string `json:"message"`
}

// WebhookEvent is a verified event. Type says what happened and Data holds its payload, so switch on Data:
// *InboundMessage for message.received, *Reaction for message.reaction, *Edit for message.edited, *Message for message.status and message.refused, *Channel for
// channel.updated and *WebhookTest for webhook.test. A type this SDK does not know yet leaves Data as the raw
// json.RawMessage, so a new event never breaks a receiver. ID is the webhook-id header, the same on every retry, so skip
// an ID you have handled. Mode is ModeTest or ModeLive, so one address can hear both, and empty on events sent before
// 12 December 2026.
type WebhookEvent struct {
	ID        string
	Type      string
	Mode      Mode
	Timestamp string
	Workspace Workspace
	Data      any
}

// WebhookOption changes one verification.
type WebhookOption func(*webhookConfig)

type webhookConfig struct {
	tolerance time.Duration
}

// WithWebhookTolerance sets how far the webhook-timestamp may sit from now. The default is 5 minutes.
func WithWebhookTolerance(tolerance time.Duration) WebhookOption {
	return func(c *webhookConfig) { c.tolerance = tolerance }
}

// WebhooksService verifies the events Airbox sends to your webhook address.
type WebhooksService struct {
	client *Client
}

// Verify checks an event and returns it typed. See VerifyWebhook.
func (s *WebhooksService) Verify(payload []byte, header http.Header, secret string, options ...WebhookOption) (*WebhookEvent, error) {
	return VerifyWebhook(payload, header, secret, options...)
}

// VerifyWebhook checks the signature and the age of an event and returns it typed. It needs no API key.
//
// payload is the raw request body exactly as received, never re-encoded JSON. header is the request's headers.
// secret is the signing secret that starts with whsec_, and an empty one reads AIRBOX_WEBHOOK_SECRET.
// A refused event returns a *WebhookVerificationError and a bad secret a *WebhookConfigError.
func VerifyWebhook(payload []byte, header http.Header, secret string, options ...WebhookOption) (*WebhookEvent, error) {
	config := webhookConfig{tolerance: DefaultWebhookTolerance}
	for _, option := range options {
		option(&config)
	}

	key, err := webhookKey(secret)
	if err != nil {
		return nil, err
	}

	id := webhookHeader(header, "webhook-id")
	timestamp := webhookHeader(header, "webhook-timestamp")
	signatures := webhookHeader(header, "webhook-signature")
	if id == "" || timestamp == "" || signatures == "" || !allDigits(timestamp) {
		return nil, &WebhookVerificationError{Message: "missing or malformed webhook headers"}
	}

	sent, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, &WebhookVerificationError{Message: "malformed webhook-timestamp"}
	}
	age := time.Since(time.Unix(sent, 0))
	if age > config.tolerance || -age > config.tolerance {
		return nil, &WebhookVerificationError{Message: "webhook-timestamp is outside the tolerance"}
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(payload)
	expected := mac.Sum(nil)

	matched := false
	for _, candidate := range strings.Fields(signatures) {
		version, encoded, found := strings.Cut(candidate, ",")
		if !found || version != "v1" {
			continue
		}
		signature, err := base64.StdEncoding.DecodeString(encoded)
		if err == nil && hmac.Equal(expected, signature) {
			matched = true
		}
	}
	if !matched {
		return nil, &WebhookVerificationError{Message: "no signature matches"}
	}

	event, err := parseWebhookEvent(payload)
	if err != nil {
		return nil, err
	}
	event.ID = id

	return event, nil
}

func webhookKey(secret string) ([]byte, error) {
	if secret == "" {
		secret = os.Getenv("AIRBOX_WEBHOOK_SECRET")
	}
	if secret == "" {
		return nil, &WebhookConfigError{Message: "Pass the signing secret of your webhook or set AIRBOX_WEBHOOK_SECRET, it starts with whsec_."}
	}

	encoded := strings.TrimPrefix(secret, "whsec_")
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		key, err = base64.RawStdEncoding.DecodeString(encoded)
	}
	if err != nil || len(key) == 0 {
		return nil, &WebhookConfigError{Message: "The webhook secret is not a valid signing secret. Copy it again from the Airbox area, it starts with whsec_."}
	}

	return key, nil
}

func webhookHeader(header http.Header, name string) string {
	values := []string{}
	for key, list := range header {
		if strings.EqualFold(key, name) {
			values = append(values, list...)
		}
	}

	return strings.TrimSpace(strings.Join(values, " "))
}

func allDigits(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}

	return value != ""
}

func parseWebhookEvent(payload []byte) (*WebhookEvent, error) {
	var envelope struct {
		Type      string          `json:"type"`
		Mode      Mode            `json:"mode"`
		Timestamp string          `json:"timestamp"`
		Workspace Workspace       `json:"workspace"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil || envelope.Type == "" {
		return nil, &WebhookVerificationError{Message: "the body is not an Airbox event"}
	}

	var data any
	switch envelope.Type {
	case EventMessageReceived:
		data = &InboundMessage{}
	case EventMessageReaction:
		data = &Reaction{}
	case EventMessageEdited:
		data = &Edit{}
	case EventMessageStatus, EventMessageRefused:
		data = &Message{}
	case EventChannelUpdated:
		data = &Channel{}
	case EventWebhookTest:
		data = &WebhookTest{}
	default:
		return &WebhookEvent{Type: envelope.Type, Mode: envelope.Mode, Timestamp: envelope.Timestamp, Workspace: envelope.Workspace, Data: envelope.Data}, nil
	}
	if err := json.Unmarshal(envelope.Data, data); err != nil {
		return nil, &WebhookVerificationError{Message: "the event data does not match its type"}
	}

	return &WebhookEvent{Type: envelope.Type, Mode: envelope.Mode, Timestamp: envelope.Timestamp, Workspace: envelope.Workspace, Data: data}, nil
}
