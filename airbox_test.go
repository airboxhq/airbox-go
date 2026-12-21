package airbox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type seen struct {
	method, path, rawPath, rawQuery, contentType, accept, auth, agent, idem string
	body                                                                    []byte
	form                                                                    *http.Request
}

func server(t *testing.T, status int, contentType, answer string) (*Client, *seen) {
	t.Helper()
	baseURL, got := serve(t, status, contentType, answer)

	return NewClient("key_test", WithBaseURL(baseURL+"/")), got
}

func serve(t *testing.T, status int, contentType, answer string) (string, *seen) {
	t.Helper()
	got := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.rawPath, got.rawQuery = r.Method, r.URL.Path, r.URL.EscapedPath(), r.URL.RawQuery
		got.contentType, got.accept = r.Header.Get("Content-Type"), r.Header.Get("Accept")
		got.auth, got.agent, got.idem = r.Header.Get("Authorization"), r.Header.Get("User-Agent"), r.Header.Get("Idempotency-Key")
		if strings.HasPrefix(got.contentType, "multipart/") {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("multipart: %v", err)
			}
			got.form = r
		} else {
			got.body, _ = io.ReadAll(r.Body)
		}
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)

	return srv.URL, got
}

func jsonBody(t *testing.T, got *seen) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(got.body, &body); err != nil {
		t.Fatalf("body %q: %v", got.body, err)
	}

	return body
}

func checkCommon(t *testing.T, got *seen, method, path string) {
	t.Helper()
	if got.method != method || got.path != path {
		t.Errorf("request %s %s, want %s %s", got.method, got.path, method, path)
	}
	if got.auth != "Bearer key_test" {
		t.Errorf("auth %q", got.auth)
	}
	if got.agent != "airbox-go/0.12.0" {
		t.Errorf("agent %q", got.agent)
	}
}

func TestVersion(t *testing.T) {
	if Version != "0.12.0" {
		t.Fatal(Version)
	}
}

func TestMessagesSendKeepsWorking(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"msg_1"}`)
	data, err := c.Messages.Send(context.Background(), &SendMessageParams{To: "+77011234567", Channel: "whatsapp", Type: "text", Text: &Text{Body: "Hi"}}, WithIdempotencyKey("k1"))
	if err != nil || data["id"] != "msg_1" {
		t.Fatal(data, err)
	}
	checkCommon(t, got, "POST", "/messages")
	if got.idem != "k1" || got.contentType != "application/json" || got.accept != "application/json" {
		t.Errorf("headers %+v", got)
	}
}

func TestMessagesGet(t *testing.T) {
	c, got := server(t, 200, "application/json", `{"id":"msg_1","status":"read"}`)
	data, err := c.Messages.Get(context.Background(), "msg_1")
	if err != nil || data["status"] != "read" {
		t.Fatal(data, err)
	}
	checkCommon(t, got, "GET", "/messages/msg_1")
	if got.contentType != "" {
		t.Errorf("content type %q", got.contentType)
	}
}

func TestSendToAUserIDAndReadItBack(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"msg_3"}`)
	if _, err := c.Messages.SendText(context.Background(), SendTextParams{To: "KZ.13491208655302741918", Body: "Hi"}); err != nil {
		t.Fatal(err)
	}
	if want := `{"to":"KZ.13491208655302741918","channel":"auto","type":"text","text":{"body":"Hi"}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}

	var in InboundMessage
	if err := json.Unmarshal([]byte(`{"id":"i1","contact_id":"c1","from":null,"user_id":"KZ.13491208655302741918","username":null,"name":"Asel","channel":"whatsapp","type":"text"}`), &in); err != nil {
		t.Fatal(err)
	}
	if in.From != "" || in.UserID == nil || *in.UserID != "KZ.13491208655302741918" || in.Username != nil {
		t.Errorf("%+v", in)
	}

	var contact Contact
	if err := json.Unmarshal([]byte(`{"id":"c1","name":"KZ.13491208655302741918","phone":null,"user_id":"KZ.13491208655302741918","username":"asel"}`), &contact); err != nil {
		t.Fatal(err)
	}
	if contact.Phone != nil || *contact.UserID != "KZ.13491208655302741918" || *contact.Username != "asel" {
		t.Errorf("%+v", contact)
	}
}

func TestSendText(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"msg_2"}`)
	data, err := c.Messages.SendText(context.Background(), SendTextParams{To: "+77011234567", Body: "Hello"}, WithIdempotencyKey("k2"))
	if err != nil || data["id"] != "msg_2" {
		t.Fatal(data, err)
	}
	checkCommon(t, got, "POST", "/messages")
	if got.idem != "k2" || got.contentType != "application/json" {
		t.Errorf("headers %+v", got)
	}
	want := `{"to":"+77011234567","channel":"auto","type":"text","text":{"body":"Hello"}}`
	if string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
}

func TestSendMedia(t *testing.T) {
	cases := []struct {
		name string
		send func(*Client) error
		want string
	}{
		{"image url caption", func(c *Client) error {
			_, err := c.Messages.SendImage(context.Background(), SendImageParams{To: "+7", URL: "https://x/a.jpg", Caption: "Look", Channel: "whatsapp"})
			return err
		}, `{"to":"+7","channel":"whatsapp","type":"image","image":{"url":"https://x/a.jpg","caption":"Look"}}`},
		{"image media id", func(c *Client) error {
			_, err := c.Messages.SendImage(context.Background(), SendImageParams{To: "+7", MediaID: "med_1"})
			return err
		}, `{"to":"+7","channel":"auto","type":"image","image":{"media_id":"med_1"}}`},
		{"video", func(c *Client) error {
			_, err := c.Messages.SendVideo(context.Background(), SendVideoParams{To: "+7", MediaID: "med_2", Caption: "Clip"})
			return err
		}, `{"to":"+7","channel":"auto","type":"video","video":{"media_id":"med_2","caption":"Clip"}}`},
		{"audio", func(c *Client) error {
			_, err := c.Messages.SendAudio(context.Background(), SendAudioParams{To: "+7", URL: "https://x/a.mp3"})
			return err
		}, `{"to":"+7","channel":"auto","type":"audio","audio":{"url":"https://x/a.mp3"}}`},
		{"voice", func(c *Client) error {
			_, err := c.Messages.SendVoice(context.Background(), SendVoiceParams{To: "+7", MediaID: "med_3"})
			return err
		}, `{"to":"+7","channel":"auto","type":"voice","voice":{"media_id":"med_3"}}`},
		{"document", func(c *Client) error {
			_, err := c.Messages.SendDocument(context.Background(), SendDocumentParams{To: "+7", URL: "https://x/1042.pdf", Filename: "invoice-1042.pdf"})
			return err
		}, `{"to":"+7","channel":"auto","type":"document","document":{"url":"https://x/1042.pdf","filename":"invoice-1042.pdf"}}`},
		{"buttons", func(c *Client) error {
			_, err := c.Messages.SendButtons(context.Background(), SendButtonsParams{To: "+7", Body: "When?", Options: []ButtonOption{{ID: "today", Title: "Today"}}})
			return err
		}, `{"to":"+7","channel":"auto","type":"buttons","buttons":{"body":"When?","options":[{"id":"today","title":"Today"}]}}`},
		{"list", func(c *Client) error {
			_, err := c.Messages.SendList(context.Background(), SendListParams{To: "+7", Body: "When?", Button: "Pick", Sections: []ListSection{{Title: "Today", Rows: []ListRow{{ID: "today-18", Title: "18:00"}}}}, Channel: "whatsapp"})
			return err
		}, `{"to":"+7","channel":"whatsapp","type":"list","list":{"body":"When?","button":"Pick","sections":[{"title":"Today","rows":[{"id":"today-18","title":"18:00"}]}]}}`},
		{"location", func(c *Client) error {
			_, err := c.Messages.SendLocation(context.Background(), SendLocationParams{To: "+7", Latitude: 43.238949, Longitude: 76.889709, Name: "Pickup point"})
			return err
		}, `{"to":"+7","channel":"auto","type":"location","location":{"latitude":43.238949,"longitude":76.889709,"name":"Pickup point"}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, got := server(t, 201, "application/json", `{"id":"msg_3"}`)
			if err := tc.send(c); err != nil {
				t.Fatal(err)
			}
			checkCommon(t, got, "POST", "/messages")
			if string(got.body) != tc.want {
				t.Errorf("body %s\nwant %s", got.body, tc.want)
			}
		})
	}
}

func TestSendMediaIdempotencyKey(t *testing.T) {
	c, got := server(t, 201, "application/json", `{}`)
	if _, err := c.Messages.SendVoice(context.Background(), SendVoiceParams{To: "+7", URL: "u"}, WithIdempotencyKey("k9")); err != nil {
		t.Fatal(err)
	}
	if got.idem != "k9" {
		t.Errorf("idem %q", got.idem)
	}
}

func TestTemplatesList(t *testing.T) {
	c, got := server(t, 200, "application/json", `{"data":[{"name":"order_ready","language":"ru","category":"UTILITY","parameters":["name"],"body":"Hi {{1}}","extra":1}]}`)
	templates, err := c.Templates.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/templates")
	if len(templates) != 1 || templates[0].Name != "order_ready" || templates[0].Category != "UTILITY" || templates[0].Body != "Hi {{1}}" || templates[0].Parameters[0] != "name" {
		t.Errorf("%+v", templates)
	}
}

func TestTemplatesSendPositional(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"msg_4"}`)
	_, err := c.Templates.Send(context.Background(), "order_ready", SendTemplateParams{To: "+7", Language: "ru", Parameters: []string{"Asel", "1042"}}, WithIdempotencyKey("k4"))
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/messages")
	if got.idem != "k4" {
		t.Errorf("idem %q", got.idem)
	}
	want := `{"to":"+7","channel":"whatsapp","type":"template","template":{"name":"order_ready","language":"ru","parameters":["Asel","1042"]}}`
	if string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
}

func TestTemplatesSendNamedAndNone(t *testing.T) {
	c, got := server(t, 201, "application/json", `{}`)
	if _, err := c.Templates.Send(context.Background(), "t", SendTemplateParams{To: "+7", Language: "en", Parameters: map[string]string{"name": "Asel"}, Channel: "whatsapp"}); err != nil {
		t.Fatal(err)
	}
	if want := `{"to":"+7","channel":"whatsapp","type":"template","template":{"name":"t","language":"en","parameters":{"name":"Asel"}}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if _, err := c.Templates.Send(context.Background(), "t", SendTemplateParams{To: "+7", Language: "en"}); err != nil {
		t.Fatal(err)
	}
	if want := `{"to":"+7","channel":"whatsapp","type":"template","template":{"name":"t","language":"en"}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
}

func TestMediaUpload(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"med_1","channel":"whatsapp","mime_type":"image/png","size":4,"expires_at":"2026-12-09T10:00:00Z"}`)
	media, err := c.Media.Upload(context.Background(), strings.NewReader("\x89PNG"), UploadParams{Filename: "a.png", ContentType: "image/png"})
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/media")
	if !strings.HasPrefix(got.contentType, "multipart/form-data; boundary=") {
		t.Errorf("content type %q", got.contentType)
	}
	if got.form.FormValue("channel") != "whatsapp" {
		t.Errorf("channel %q", got.form.FormValue("channel"))
	}
	files := got.form.MultipartForm.File["file"]
	if len(files) != 1 || files[0].Filename != "a.png" || files[0].Header.Get("Content-Type") != "image/png" {
		t.Fatalf("file %+v", files)
	}
	f, _ := files[0].Open()
	defer f.Close()
	if b, _ := io.ReadAll(f); string(b) != "\x89PNG" {
		t.Errorf("bytes %q", b)
	}
	if media.ID != "med_1" || media.MimeType != "image/png" || media.Size != 4 || media.ExpiresAt == "" {
		t.Errorf("%+v", media)
	}
}

func TestMediaUploadDefaults(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"med_2"}`)
	if _, err := c.Media.Upload(context.Background(), strings.NewReader("x"), UploadParams{Channel: "instagram"}); err != nil {
		t.Fatal(err)
	}
	file := got.form.MultipartForm.File["file"][0]
	if file.Filename != "file" || file.Header.Get("Content-Type") != "application/octet-stream" || got.form.FormValue("channel") != "instagram" {
		t.Errorf("%+v %q", file.Header, got.form.FormValue("channel"))
	}
}

func TestMediaDownload(t *testing.T) {
	want := []byte{0, 1, 2, 0xff, 0xfe}
	c, got := server(t, 200, "image/png", string(want))
	data, err := c.Media.Download(context.Background(), "med_1")
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/media/med_1")
	if got.accept != "*/*" {
		t.Errorf("accept %q", got.accept)
	}
	if string(data) != string(want) {
		t.Errorf("bytes %v", data)
	}
}

func TestMediaDownloadError(t *testing.T) {
	c, _ := server(t, 404, "application/json", `{"error":{"code":"media_not_found","message":"No such file.","request_id":"req_9"}}`)
	data, err := c.Media.Download(context.Background(), "med_x")
	var refusal *Error
	if data != nil || !errors.As(err, &refusal) || refusal.Code != "media_not_found" || refusal.Status != 404 || refusal.RequestID != "req_9" {
		t.Fatal(data, err)
	}
}

func TestContactsConsent(t *testing.T) {
	answer := `{"phone":"+77011234567","contact_id":"con_1","channel":"whatsapp","granted":true,"recorded_at":"2026-12-02T10:00:00Z"}`
	c, got := server(t, 201, "application/json", answer)
	consent, err := c.Contacts.GrantConsent(context.Background(), "+77011234567")
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/contacts/+77011234567/consent")
	if got.rawPath != "/contacts/%2B77011234567/consent" || len(got.body) != 0 || got.contentType != "" {
		t.Errorf("raw %q body %q ct %q", got.rawPath, got.body, got.contentType)
	}
	if !consent.Granted || consent.ContactID != "con_1" || consent.Phone != "+77011234567" {
		t.Errorf("%+v", consent)
	}

	c, got = server(t, 200, "application/json", strings.Replace(answer, "true", "false", 1))
	consent, err = c.Contacts.WithdrawConsent(context.Background(), "+77011234567")
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "DELETE", "/contacts/+77011234567/consent")
	if got.rawPath != "/contacts/%2B77011234567/consent" || consent.Granted {
		t.Errorf("raw %q %+v", got.rawPath, consent)
	}
}

const contactJSON = `{"id":"0199c5e2-1f0a-7a42-8d1e-5b7c9a2e4f10","name":"Асель","phone":"+77011234567","instagram_id":null,"channel":"whatsapp","free_text_until":"2026-10-10T09:28:00+00:00","consent":true,"opted_out":false,"last_message_at":"2026-10-09T09:30:00+00:00","created_at":"2026-09-14T11:05:00+00:00"}`

func TestContactsList(t *testing.T) {
	c, got := server(t, 200, "application/json", `{"data":[`+contactJSON+`],"has_more":false}`)
	page, err := c.Contacts.List(context.Background(), ListContactsParams{Phone: "+77011234567"})
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/contacts")
	if got.rawQuery != "phone=%2B77011234567" {
		t.Errorf("query %q", got.rawQuery)
	}
	if len(page.Data) != 1 || page.HasMore {
		t.Fatalf("%+v", page)
	}
	contact := page.Data[0]
	if contact.ID != "0199c5e2-1f0a-7a42-8d1e-5b7c9a2e4f10" || contact.Name != "Асель" || *contact.Phone != "+77011234567" || contact.InstagramID != nil ||
		*contact.Channel != "whatsapp" || !contact.Consent || contact.OptedOut || *contact.LastMessageAt != "2026-10-09T09:30:00+00:00" {
		t.Errorf("%+v", contact)
	}
}

func TestContactsListQuery(t *testing.T) {
	c, got := server(t, 200, "application/json", `{"data":[],"has_more":true}`)
	page, err := c.Contacts.List(context.Background(), ListContactsParams{})
	if err != nil || got.rawQuery != "" || page.Data == nil || len(page.Data) != 0 || !page.HasMore {
		t.Errorf("query %q page %+v err %v", got.rawQuery, page, err)
	}

	if _, err := c.Contacts.List(context.Background(), ListContactsParams{Limit: 50, After: "abc"}); err != nil || got.rawQuery != "after=abc&limit=50" {
		t.Errorf("query %q err %v", got.rawQuery, err)
	}
}

func TestContactsGet(t *testing.T) {
	c, got := server(t, 200, "application/json", contactJSON)
	contact, err := c.Contacts.Get(context.Background(), "0199c5e2-1f0a-7a42-8d1e-5b7c9a2e4f10")
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/contacts/0199c5e2-1f0a-7a42-8d1e-5b7c9a2e4f10")
	if contact.Name != "Асель" || contact.FreeTextUntil == nil || !contact.Consent {
		t.Errorf("%+v", contact)
	}
}

func TestContactsGetNotFound(t *testing.T) {
	c, _ := server(t, 404, "application/json", `{"error":{"code":"not_found","message":"No such contact.","request_id":"req_1"}}`)
	_, err := c.Contacts.Get(context.Background(), "nope")
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Status != 404 || refusal.Code != "not_found" || refusal.RequestID != "req_1" {
		t.Errorf("%v", err)
	}
}

func TestContactsListMessages(t *testing.T) {
	answer := `{"data":[
		{"direction":"outbound","id":"m2","to":"+77011234567","contact_id":"c1","channel":"whatsapp","type":"text","text":{"body":"Готов"},"status":"read","error":null,"sent_by":"api","created_at":"2026-10-09T09:30:00+00:00","sent_at":"2026-10-09T09:30:00+00:00","delivered_at":"2026-10-09T09:30:02+00:00","read_at":"2026-10-09T09:31:15+00:00"},
		{"direction":"inbound","id":"m1","contact_id":"c1","from":"+77011234567","name":"Асель","channel":"whatsapp","type":"text","text":{"body":"Когда?"},"received_at":"2026-10-09T09:28:00+00:00","free_text_until":"2026-10-10T09:28:00+00:00"}
	],"has_more":true}`
	c, got := server(t, 200, "application/json", answer)
	page, err := c.Contacts.ListMessages(context.Background(), "c1", ListMessagesParams{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/contacts/c1/messages")
	if got.rawQuery != "limit=50" {
		t.Errorf("query %q", got.rawQuery)
	}
	if len(page.Data) != 2 || !page.HasMore {
		t.Fatalf("%+v", page)
	}
	out, in := page.Data[0], page.Data[1]
	if out.Direction != "outbound" || out.To != "+77011234567" || out.Status != "read" || out.Text.Body != "Готов" || out.SentBy != "api" || *out.ReadAt != "2026-10-09T09:31:15+00:00" {
		t.Errorf("%+v", out)
	}
	if in.Direction != "inbound" || in.From != "+77011234567" || in.Name != "Асель" || in.Text.Body != "Когда?" || in.ReceivedAt != "2026-10-09T09:28:00+00:00" || *in.FreeTextUntil != "2026-10-10T09:28:00+00:00" {
		t.Errorf("%+v", in)
	}

	if _, err := c.Contacts.ListMessages(context.Background(), "c1", ListMessagesParams{}); err != nil || got.rawQuery != "" {
		t.Errorf("query %q err %v", got.rawQuery, err)
	}
	if _, err := c.Contacts.ListMessages(context.Background(), "c1", ListMessagesParams{After: "m1"}); err != nil || got.rawQuery != "after=m1" {
		t.Errorf("query %q err %v", got.rawQuery, err)
	}
}

func TestChannelsList(t *testing.T) {
	c, got := server(t, 200, "application/json", `{"data":[{"channel":"whatsapp","status":"connected","disconnect_reason":null,"sends_to":"customers","account":{"address":"+77010000000","name":null,"url":null},"quality":"green","limits":{"new_customers_per_day":250,"new_customers_last_24h":12,"messages_per_second":80},"health":{"status":"blocked","reasons":[{"part":"account","status":"blocked","cause":"payment_failed"},{"part":"business","status":"limited","cause":null}],"name_status":"approved","checked_at":"2026-12-08T10:00:00+05:00","free_replies":{"used":812,"limit":1000,"month":"2026-12","runs_out_on":"2026-12-27","as_of":"2026-12-21T08:00:00+05:00"}},"rules":{"free_text_window_hours":24,"templates":true,"receipts":["sent","read"]},"alerts":[],"whatsapp":{"shared_with_phone_app":true},"new_key":1},{"channel":"instagram","status":"disconnected","disconnect_reason":"access_revoked","sends_to":"x","account":null,"quality":null}]}`)
	channels, err := c.Channels.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "GET", "/channels")
	if len(channels) != 2 {
		t.Fatal(channels)
	}
	w := channels[0]
	if w.Channel != "whatsapp" || w.Account.Address != "+77010000000" || w.Account.Name != nil || *w.Quality != "green" ||
		w.Limits.MessagesPerSecond != 80 || w.Limits.NewCustomersPerDay != 250 || w.Rules.FreeTextWindowHours != 24 ||
		!w.Rules.Templates || w.Rules.Receipts[1] != "read" || !w.WhatsApp.SharedWithPhoneApp {
		t.Errorf("%+v", w)
	}
	h := w.Health
	if *w.Limits.NewCustomersLast24h != 12 || *h.Status != "blocked" || len(h.Reasons) != 2 || h.Reasons[0].Part != "account" ||
		*h.Reasons[0].Cause != "payment_failed" || h.Reasons[1].Status != "limited" || h.Reasons[1].Cause != nil || *h.NameStatus != "approved" {
		t.Errorf("%+v", h)
	}
	fr := h.FreeReplies
	if fr == nil || fr.Used != 812 || fr.Limit != 1000 || fr.Month != "2026-12" || *fr.RunsOutOn != "2026-12-27" || *fr.AsOf != "2026-12-21T08:00:00+05:00" {
		t.Errorf("%+v", fr)
	}
	if w.DisconnectReason != nil || *channels[1].DisconnectReason != "access_revoked" {
		t.Errorf("%v %v", w.DisconnectReason, channels[1].DisconnectReason)
	}
	if channels[1].Account != nil || channels[1].Quality != nil || channels[1].WhatsApp != nil || channels[1].Health != nil {
		t.Errorf("%+v", channels[1])
	}
}

func TestTestInbound(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"in_1","contact_id":"con_1","from":"+77011234567","name":"Asel","channel":"whatsapp","type":"text","text":{"body":"Hello"},"received_at":"2026-12-02T10:00:00Z","free_text_until":"2026-12-03T10:00:00Z"}`)
	message, err := c.Test.Inbound(context.Background(), InboundParams{From: "+77011234567", Text: "Hello", Name: "Asel"})
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/test/inbound")
	if want := `{"from":"+77011234567","text":{"body":"Hello"},"name":"Asel"}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if got.contentType != "application/json" || got.idem != "" {
		t.Errorf("headers %+v", got)
	}
	if message.ID != "in_1" || message.Text.Body != "Hello" || *message.FreeTextUntil == "" {
		t.Errorf("%+v", message)
	}
}

func TestTestInboundTap(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"in_3","type":"button_reply","button_reply":{"id":"today","title":"Today","reply_to":"msg_1"},"text":{"body":"Today"}}`)
	message, err := c.Test.Inbound(context.Background(), InboundParams{From: "+7", Type: "button_reply", ButtonReply: &ButtonOption{ID: "today", Title: "Today"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"from":"+7","type":"button_reply","button_reply":{"id":"today","title":"Today"}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if message.ButtonReply == nil || message.ButtonReply.ID != "today" || *message.ButtonReply.ReplyTo != "msg_1" {
		t.Errorf("%+v", message.ButtonReply)
	}
}

func TestTestInboundFile(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"in_2"}`)
	if _, err := c.Test.Inbound(context.Background(), InboundParams{From: "+7", Name: "A", Type: "image", Caption: "Receipt"}); err != nil {
		t.Fatal(err)
	}
	if want := `{"from":"+7","name":"A","type":"image","caption":"Receipt"}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
}

func TestErrorAnswer(t *testing.T) {
	c, _ := server(t, 422, "application/json", `{"error":{"code":"outside_window","message":"Use a template.","request_id":"req_1","message_id":"msg_7"}}`)
	_, err := c.Templates.List(context.Background())
	var refusal *Error
	if !errors.As(err, &refusal) {
		t.Fatal(err)
	}
	if refusal.Code != "outside_window" || refusal.Status != 422 || refusal.RequestID != "req_1" || refusal.MessageID != "msg_7" || refusal.Message != "Use a template." {
		t.Errorf("%+v", refusal)
	}
	if !strings.Contains(refusal.Error(), "req_1") {
		t.Error(refusal.Error())
	}
}

func TestErrorWithoutJSON(t *testing.T) {
	c, _ := server(t, 502, "text/html", `<html>`)
	_, err := c.Channels.List(context.Background())
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Code != "http_502" || refusal.Status != 502 {
		t.Fatal(err)
	}
}

func TestNetworkError(t *testing.T) {
	c := NewClient("k", WithBaseURL("http://127.0.0.1:1"))
	_, err := c.Channels.List(context.Background())
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Code != "network_error" || refusal.Status != 0 {
		t.Fatal(err)
	}
}

func TestInboundReplyToAndEditedAt(t *testing.T) {
	var in InboundMessage
	if err := json.Unmarshal([]byte(`{"id":"i1","contact_id":"c1","from":"igsid","name":"Asel","channel":"instagram","type":"text","reply_to":{"type":"story","id":"st1","url":null},"edited_at":"2026-10-09T09:31:00+00:00"}`), &in); err != nil {
		t.Fatal(err)
	}
	if in.ReplyTo == nil || in.ReplyTo.Type != "story" || in.ReplyTo.ID != "st1" || in.ReplyTo.URL != nil || in.EditedAt == nil || *in.EditedAt != "2026-10-09T09:31:00+00:00" {
		t.Errorf("%+v", in)
	}

	var plain InboundMessage
	if err := json.Unmarshal([]byte(`{"id":"i2","reply_to":null,"edited_at":null}`), &plain); err != nil {
		t.Fatal(err)
	}
	if plain.ReplyTo != nil || plain.EditedAt != nil {
		t.Errorf("%+v", plain)
	}

	var turn ConversationMessage
	if err := json.Unmarshal([]byte(`{"direction":"inbound","id":"i3","reply_to":{"type":"story","id":"st2","url":"https://x"},"edited_at":null}`), &turn); err != nil {
		t.Fatal(err)
	}
	if turn.ReplyTo == nil || *turn.ReplyTo.URL != "https://x" || turn.EditedAt != nil {
		t.Errorf("%+v", turn)
	}
}

func TestTestInboundStoryReply(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"i1","reply_to":{"type":"story","id":"st1","url":"https://x"},"edited_at":null}`)
	message, err := c.Test.Inbound(context.Background(), InboundParams{From: "+7", Text: "Nice", ReplyTo: &ReplyTo{Type: "story", ID: "st1"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"from":"+7","text":{"body":"Nice"},"reply_to":{"type":"story","id":"st1","url":null}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if message.ReplyTo == nil || message.ReplyTo.ID != "st1" {
		t.Errorf("%+v", message)
	}
}

func TestTestReaction(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"message_id":"m1","contact_id":"c1","from":"+7","user_id":null,"username":null,"channel":"simulator","emoji":"x","action":"added","reacted_at":"2026-10-09T09:30:00+00:00"}`)
	reaction, err := c.Test.Reaction(context.Background(), ReactionParams{From: "+7", MessageID: "m1", Emoji: "x"})
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/test/inbound")
	if want := `{"from":"+7","type":"reaction","reaction":{"message_id":"m1","emoji":"x"}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if reaction.MessageID == nil || *reaction.MessageID != "m1" || reaction.Action != "added" || reaction.Channel != "simulator" || reaction.UserID != nil {
		t.Errorf("%+v", reaction)
	}

	c, got = server(t, 201, "application/json", `{"message_id":null,"contact_id":"c1","from":"+7","user_id":null,"username":null,"channel":"simulator","emoji":"","action":"removed","reacted_at":"2026-10-09T09:30:00+00:00"}`)
	reaction, err = c.Test.Reaction(context.Background(), ReactionParams{From: "+7", MessageID: "m1", Action: "removed"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"from":"+7","type":"reaction","reaction":{"message_id":"m1","action":"removed"}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if reaction.MessageID != nil || reaction.Action != "removed" || reaction.Emoji != "" {
		t.Errorf("%+v", reaction)
	}
}

func TestTestEdit(t *testing.T) {
	c, got := server(t, 201, "application/json", `{"id":"m1","contact_id":"c1","from":"+7","user_id":null,"username":null,"channel":"simulator","text":"New","edit_count":2,"edited_at":"2026-10-09T09:30:00+00:00"}`)
	edit, err := c.Test.Edit(context.Background(), EditParams{From: "+7", MessageID: "m1", Text: "New"})
	if err != nil {
		t.Fatal(err)
	}
	checkCommon(t, got, "POST", "/test/inbound")
	if want := `{"from":"+7","type":"edit","edit":{"message_id":"m1","text":"New"}}`; string(got.body) != want {
		t.Errorf("body %s", got.body)
	}
	if edit.ID != "m1" || edit.Text != "New" || edit.EditCount != 2 || edit.EditedAt == "" {
		t.Errorf("%+v", edit)
	}
}

func TestChannelsListHealthWithoutFreeRepliesAndWithAnUnverifiedBusiness(t *testing.T) {
	c, _ := server(t, 200, "application/json", `{"data":[{"channel":"whatsapp","status":"connected","health":{"status":"limited","reasons":[{"part":"business","status":"limited","cause":"business_not_verified"}],"name_status":"approved","checked_at":"2026-12-08T10:00:00+05:00","free_replies":null}},{"channel":"whatsapp","status":"connected","health":{"status":"available","reasons":[],"name_status":null,"checked_at":null}}]}`)
	channels, err := c.Channels.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if channels[0].Health.FreeReplies != nil || channels[1].Health.FreeReplies != nil || *channels[0].Health.Reasons[0].Cause != "business_not_verified" {
		t.Errorf("%+v %+v", channels[0].Health, channels[1].Health)
	}
}
