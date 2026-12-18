package airbox

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

const (
	hookSecret    = "whsec_YWlyYm94LXNkay10ZXN0LXNlY3JldC0zMi1ieXRlcyE="
	vectorBody    = `{"type":"webhook.test","timestamp":"2026-10-09T09:30:00+00:00","workspace":{"id":"0199c5e2-0d4b-7e21-a3f6-8c2b1e7d9a40","name":"Smile Clinic"},"data":{"message":"Checking the webhook address. If this event arrived, everything is set up."}}`
	vectorSig     = "v1,6olGQmjZo1MmlZQTg8z4rjCca/jJazwp8JlQuAUA1ww="
	vectorStamp   = "1760002200"
	vectorID      = "msg_test_1"
	workspaceJSON = `{"id":"ws_1","name":"Smile Clinic"}`
)

func hookKey(t *testing.T) []byte {
	t.Helper()
	key, err := base64.StdEncoding.DecodeString(hookSecret[len("whsec_"):])
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func sign(t *testing.T, key []byte, id, stamp, body string) string {
	t.Helper()
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + stamp + "." + body))

	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func signedHeader(t *testing.T, body string, offset time.Duration) http.Header {
	t.Helper()
	stamp := strconv.FormatInt(time.Now().Add(offset).Unix(), 10)
	header := http.Header{}
	header.Set("webhook-id", "msg_1")
	header.Set("webhook-timestamp", stamp)
	header.Set("webhook-signature", sign(t, hookKey(t), "msg_1", stamp, body))

	return header
}

func envelope(kind, data string) string {
	return `{"type":"` + kind + `","mode":"live","timestamp":"2026-10-09T09:30:00+00:00","workspace":` + workspaceJSON + `,"data":` + data + `}`
}

func refused(t *testing.T, err error) {
	t.Helper()
	var refusal *WebhookVerificationError
	if !errors.As(err, &refusal) {
		t.Fatalf("want a *WebhookVerificationError, got %v", err)
	}
}

func TestVerifyWebhookFixedVector(t *testing.T) {
	header := http.Header{}
	header.Set("webhook-id", vectorID)
	header.Set("webhook-timestamp", vectorStamp)
	header.Set("webhook-signature", vectorSig)

	event, err := VerifyWebhook([]byte(vectorBody), header, hookSecret, WithWebhookTolerance(100*365*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	data, ok := event.Data.(*WebhookTest)
	if event.Type != EventWebhookTest || !ok || data.Message == "" || event.Workspace.Name != "Smile Clinic" || event.Mode != "" || event.ID != vectorID {
		t.Fatalf("%+v", event)
	}

	if _, err := VerifyWebhook([]byte(vectorBody), header, hookSecret); err == nil {
		t.Fatal("a 2025 timestamp must be stale")
	} else {
		refused(t, err)
	}
}

func TestVerifyWebhookTypedEvents(t *testing.T) {
	message := `{"id":"m1","to":"+77011234567","contact_id":"c1","channel":"whatsapp","type":"text","text":{"body":"Hi"},"status":"refused","error":{"code":"no_consent","message":"No."},"sent_by":"api","created_at":"2026-10-09T09:30:00+00:00","sent_at":null,"delivered_at":null,"read_at":null}`
	cases := map[string]string{
		EventMessageReceived: `{"id":"m1","contact_id":"c1","from":"+77011234567","name":"Asel","channel":"whatsapp","type":"voice","voice":{"media_id":"med_1","mime_type":"audio/ogg","sha256":null,"expires_at":null},"received_at":"2026-10-09T09:30:00+00:00","free_text_until":null}`,
		EventMessageReaction: `{"message_id":null,"contact_id":"c1","from":"+77011234567","user_id":null,"username":null,"channel":"whatsapp","emoji":"x","action":"added","reacted_at":"2026-10-09T09:30:00+00:00"}`,
		EventMessageEdited:   `{"id":"m1","contact_id":"c1","from":null,"user_id":null,"username":null,"channel":"instagram","text":"New","edit_count":1,"edited_at":"2026-10-09T09:30:00+00:00"}`,
		EventMessageStatus:   message,
		EventMessageRefused:  message,
		EventChannelUpdated:  `{"channel":"whatsapp","status":"connected","disconnect_reason":null,"sends_to":"whatsapp","account":{"address":"+7 727 355 00 00","name":null,"url":null},"quality":"high","limits":{"new_customers_per_day":2000,"new_customers_last_24h":140,"messages_per_second":80},"rules":{"free_text_window_hours":24,"templates":true,"receipts":["delivered"]},"alerts":[]}`,
		EventWebhookTest:     `{"message":"Hello"}`,
	}
	for kind, data := range cases {
		body := envelope(kind, data)
		event, err := VerifyWebhook([]byte(body), signedHeader(t, body, 0), hookSecret)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if event.ID != "msg_1" || event.Type != kind || event.Mode != ModeLive || event.Timestamp != "2026-10-09T09:30:00+00:00" || event.Workspace.ID != "ws_1" {
			t.Fatalf("%s: %+v", kind, event)
		}
		switch data := event.Data.(type) {
		case *InboundMessage:
			if kind != EventMessageReceived || data.Voice == nil || *data.Voice.MediaID != "med_1" || data.Voice.SHA256 != nil {
				t.Fatalf("%s: %+v", kind, data)
			}
		case *Reaction:
			if kind != EventMessageReaction || data.MessageID != nil || data.Emoji != "x" || data.Action != "added" || data.From == nil {
				t.Fatalf("%s: %+v", kind, data)
			}
		case *Edit:
			if kind != EventMessageEdited || data.ID != "m1" || data.Text != "New" || data.EditCount != 1 || data.From != nil {
				t.Fatalf("%s: %+v", kind, data)
			}
		case *Message:
			if data.Status != "refused" || data.Error == nil || data.Error.Code != "no_consent" || data.Text.Body != "Hi" {
				t.Fatalf("%s: %+v", kind, data)
			}
		case *Channel:
			if kind != EventChannelUpdated || data.Channel != "whatsapp" || data.Limits.MessagesPerSecond != 80 {
				t.Fatalf("%s: %+v", kind, data)
			}
		case *WebhookTest:
			if kind != EventWebhookTest || data.Message != "Hello" {
				t.Fatalf("%s: %+v", kind, data)
			}
		default:
			t.Fatalf("%s: unexpected %T", kind, data)
		}
	}
}

func TestVerifyWebhookUnknownTypeKeepsRawData(t *testing.T) {
	body := envelope("template.approved", `{"name":"order_ready"}`)
	event, err := VerifyWebhook([]byte(body), signedHeader(t, body, 0), hookSecret)
	if err != nil {
		t.Fatal(err)
	}
	raw, ok := event.Data.(json.RawMessage)
	if event.Type != "template.approved" || !ok || string(raw) != `{"name":"order_ready"}` {
		t.Fatalf("%+v", event)
	}
}

func TestVerifyWebhookRefusals(t *testing.T) {
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)
	good := func() http.Header { return signedHeader(t, body, 0) }

	changed := []byte(envelope(EventWebhookTest, `{"message":"Hellp"}`))
	if _, err := VerifyWebhook(changed, good(), hookSecret); err == nil {
		t.Error("a changed body passed")
	} else {
		refused(t, err)
	}

	if _, err := VerifyWebhook([]byte(body), good(), "whsec_b3RoZXItc2VjcmV0"); err == nil {
		t.Error("a wrong secret passed")
	} else {
		refused(t, err)
	}

	for _, offset := range []time.Duration{-301 * time.Second, 301 * time.Second} {
		if _, err := VerifyWebhook([]byte(body), signedHeader(t, body, offset), hookSecret); err == nil {
			t.Errorf("offset %v passed", offset)
		} else {
			refused(t, err)
		}
	}
	if _, err := VerifyWebhook([]byte(body), signedHeader(t, body, -290*time.Second), hookSecret); err != nil {
		t.Errorf("290 s old: %v", err)
	}
	if _, err := VerifyWebhook([]byte(body), signedHeader(t, body, -10*time.Minute), hookSecret, WithWebhookTolerance(time.Hour)); err != nil {
		t.Errorf("custom tolerance: %v", err)
	}

	for _, name := range []string{"webhook-id", "webhook-timestamp", "webhook-signature"} {
		header := good()
		header.Del(name)
		if _, err := VerifyWebhook([]byte(body), header, hookSecret); err == nil {
			t.Errorf("missing %s passed", name)
		} else {
			refused(t, err)
		}
	}
	if _, err := VerifyWebhook([]byte(body), http.Header{}, hookSecret); err == nil {
		t.Error("no headers passed")
	} else {
		refused(t, err)
	}

	for _, stamp := range []string{"17600x2200", "-1760002200", "1760002200.5", " "} {
		header := good()
		header.Set("webhook-timestamp", stamp)
		header.Set("webhook-signature", sign(t, hookKey(t), "msg_1", stamp, body))
		if _, err := VerifyWebhook([]byte(body), header, hookSecret); err == nil {
			t.Errorf("timestamp %q passed", stamp)
		} else {
			refused(t, err)
		}
	}

	header := good()
	header.Set("webhook-signature", "v2,"+header.Get("webhook-signature")[3:])
	if _, err := VerifyWebhook([]byte(body), header, hookSecret); err == nil {
		t.Error("a v2 signature passed")
	} else {
		refused(t, err)
	}

	if _, err := VerifyWebhook([]byte("not json"), signedHeader(t, "not json", 0), hookSecret); err == nil {
		t.Error("a non-JSON body passed")
	} else {
		refused(t, err)
	}
}

func TestVerifyWebhookSignatureLists(t *testing.T) {
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)

	header := signedHeader(t, body, 0)
	header.Set("webhook-signature", "v1,wrong "+header.Get("webhook-signature"))
	if _, err := VerifyWebhook([]byte(body), header, hookSecret); err != nil {
		t.Errorf("wrong then right: %v", err)
	}

	header = signedHeader(t, body, 0)
	header.Set("webhook-signature", "v2,other "+header.Get("webhook-signature")+" v1,"+base64.StdEncoding.EncodeToString([]byte("x")))
	if _, err := VerifyWebhook([]byte(body), header, hookSecret); err != nil {
		t.Errorf("mixed versions: %v", err)
	}
}

func TestVerifyWebhookHeaderNamesAreCaseInsensitive(t *testing.T) {
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)
	signed := signedHeader(t, body, 0)
	header := http.Header{
		"WEBHOOK-ID":        {signed.Get("webhook-id")},
		"Webhook-Timestamp": {signed.Get("webhook-timestamp")},
		"webhook-signature": {signed.Get("webhook-signature")},
	}
	if _, err := VerifyWebhook([]byte(body), header, hookSecret); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyWebhookSecretWithoutPrefix(t *testing.T) {
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)
	if _, err := VerifyWebhook([]byte(body), signedHeader(t, body, 0), hookSecret[len("whsec_"):]); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyWebhookSecretFromEnvironment(t *testing.T) {
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)
	t.Setenv("AIRBOX_WEBHOOK_SECRET", hookSecret)
	if _, err := VerifyWebhook([]byte(body), signedHeader(t, body, 0), ""); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyWebhookConfigurationErrors(t *testing.T) {
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)
	t.Setenv("AIRBOX_WEBHOOK_SECRET", "")
	for _, secret := range []string{"", "whsec_", "whsec_!!not base64!!"} {
		_, err := VerifyWebhook([]byte(body), signedHeader(t, body, 0), secret)
		var config *WebhookConfigError
		if !errors.As(err, &config) {
			t.Errorf("secret %q: want a *WebhookConfigError, got %v", secret, err)
		}
		var refusal *WebhookVerificationError
		if errors.As(err, &refusal) {
			t.Errorf("secret %q: a configuration error is not a bad signature", secret)
		}
	}
}

func TestWebhooksServiceNeedsNoKey(t *testing.T) {
	client := NewClient("")
	body := envelope(EventWebhookTest, `{"message":"Hello"}`)
	event, err := client.Webhooks.Verify([]byte(body), signedHeader(t, body, 0), hookSecret)
	if err != nil || event.Type != EventWebhookTest {
		t.Fatal(event, err)
	}
}
