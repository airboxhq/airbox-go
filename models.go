package airbox

import "encoding/json"

// SendMessageParams is the body of POST /v1/messages: who, on which channel, and one kind of content.
type SendMessageParams struct {
	// To is a phone in E.164 for WhatsApp, or the From of the customer's message for Instagram.
	To string `json:"to"`
	// Channel is "whatsapp", "instagram" or "auto".
	Channel string `json:"channel"`
	// Type is "text", "template", "image", "video", "audio" or "voice".
	Type     string    `json:"type"`
	Text     *Text     `json:"text,omitempty"`
	Template *Template `json:"template,omitempty"`
	Image    *Image    `json:"image,omitempty"`
	Video    *Image    `json:"video,omitempty"`
	Audio    *Voice    `json:"audio,omitempty"`
	Voice    *Voice    `json:"voice,omitempty"`
}

// Text is a text message's content.
type Text struct {
	Body string `json:"body"`
}

// Template is an approved WhatsApp template. Templates.List fills every field. In a send, Name, Language
// and Parameters (the values for its placeholders, in order) are what count.
type Template struct {
	Name       string   `json:"name"`
	Language   string   `json:"language"`
	Category   string   `json:"category,omitempty"`
	Parameters []string `json:"parameters,omitempty"`
	Body       string   `json:"body,omitempty"`
}

// Image is a photo or a video, by public link or by an uploaded file's id.
type Image struct {
	URL     string `json:"url,omitempty"`
	MediaID string `json:"media_id,omitempty"`
	Caption string `json:"caption,omitempty"`
}

// Voice is a voice note or audio, by public link or by an uploaded file's id.
type Voice struct {
	URL     string `json:"url,omitempty"`
	MediaID string `json:"media_id,omitempty"`
}

// SendTextParams is a text message. An empty Channel means "auto".
type SendTextParams struct {
	To      string
	Body    string
	Channel string
}

// SendImageParams is an image, by URL or MediaID. Caption is optional. An empty Channel means "auto".
type SendImageParams struct {
	To      string
	URL     string
	MediaID string
	Caption string
	Channel string
}

// SendVideoParams is a video, by URL or MediaID. Caption is optional. An empty Channel means "auto".
type SendVideoParams struct {
	To      string
	URL     string
	MediaID string
	Caption string
	Channel string
}

// SendAudioParams is an audio file, by URL or MediaID. An empty Channel means "auto".
type SendAudioParams struct {
	To      string
	URL     string
	MediaID string
	Channel string
}

// SendVoiceParams is a voice message, by URL or MediaID. An empty Channel means "auto".
type SendVoiceParams struct {
	To      string
	URL     string
	MediaID string
	Channel string
}

// SendTemplateParams is a template send. An empty Channel means "whatsapp".
type SendTemplateParams struct {
	To       string
	Language string
	// Parameters is a []string for positional placeholders or a map[string]string for named ones. Left out when nil.
	Parameters any
	Channel    string
}

// UploadParams describes a file to upload. An empty Channel means "whatsapp".
type UploadParams struct {
	// Filename defaults to "file".
	Filename string
	// ContentType defaults to "application/octet-stream".
	ContentType string
	Channel     string
}

// InboundParams is a made-up customer message. Text is the body. Name, Type and Caption are optional.
type InboundParams struct {
	From    string
	Text    string
	Name    string
	Type    string
	Caption string
}

// ListContactsParams filters a contacts list. Zero values mean "not given".
type ListContactsParams struct {
	// Phone in E.164, such as "+77011234567". Lists only the contact with this phone.
	Phone string
	// Limit is how many contacts to return, 1 to 100. The API's default is 20.
	Limit int
	// After is the ID of the last contact on the previous page.
	After string
}

// ListMessagesParams pages a conversation. Zero values mean "not given".
type ListMessagesParams struct {
	// Limit is how many messages to return, 1 to 100. The API's default is 20.
	Limit int
	// After is the ID of the last message on the previous page.
	After string
}

// Media is an uploaded file, ready to send by its ID.
type Media struct {
	ID        string `json:"id"`
	Channel   string `json:"channel"`
	MimeType  string `json:"mime_type"`
	Size      int64  `json:"size"`
	ExpiresAt string `json:"expires_at"`
}

// Consent is a contact's consent state after granting or withdrawing it.
type Consent struct {
	Phone      string `json:"phone"`
	ContactID  string `json:"contact_id"`
	Channel    string `json:"channel"`
	Granted    bool   `json:"granted"`
	RecordedAt string `json:"recorded_at"`
}

// InboundMessage is the customer message a test call wrote.
type InboundMessage struct {
	ID        string `json:"id"`
	ContactID string `json:"contact_id"`
	From      string `json:"from"`
	Name      string `json:"name"`
	Channel   string `json:"channel"`
	Type      string `json:"type"`
	Text      *Text  `json:"text"`
	// Voice, Audio, Image and Video hold a customer's file, as Type says.
	Voice         *InboundMedia `json:"voice"`
	Audio         *InboundMedia `json:"audio"`
	Image         *InboundMedia `json:"image"`
	Video         *InboundMedia `json:"video"`
	ReceivedAt    string        `json:"received_at"`
	FreeTextUntil *string       `json:"free_text_until"`
}

// InboundMedia is a file a customer sent. Download it with Media.Download and MediaID before ExpiresAt.
type InboundMedia struct {
	MediaID   *string `json:"media_id"`
	MimeType  *string `json:"mime_type"`
	SHA256    *string `json:"sha256"`
	ExpiresAt *string `json:"expires_at"`
	Caption   *string `json:"caption"`
}

// Message is a message you sent, with its status. The content sits under Text, Template, Image, Video, Audio
// or Voice, as Type says.
type Message struct {
	ID        string    `json:"id"`
	To        *string   `json:"to"`
	ContactID *string   `json:"contact_id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"`
	Text      *Text     `json:"text"`
	Template  *Template `json:"template"`
	Image     *Image    `json:"image"`
	Video     *Image    `json:"video"`
	Audio     *Voice    `json:"audio"`
	Voice     *Voice    `json:"voice"`
	// Status is queued, sent, delivered, read, failed or refused.
	Status      string        `json:"status"`
	Error       *MessageError `json:"error"`
	SentBy      string        `json:"sent_by"`
	CreatedAt   string        `json:"created_at"`
	SentAt      *string       `json:"sent_at"`
	DeliveredAt *string       `json:"delivered_at"`
	ReadAt      *string       `json:"read_at"`
}

// MessageError is why a message failed or was refused.
type MessageError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Channel is one of your channels with its status, limits and rules.
type Channel struct {
	Channel string `json:"channel"`
	Status  string `json:"status"`
	// DisconnectReason says why a disconnected channel was cut: client_disconnected, phone_inactive, phone_changed, number_reregistered, account_deleted, disabled, access_revoked or other. Nil for any other status. More may come.
	DisconnectReason *string           `json:"disconnect_reason"`
	SendsTo          string            `json:"sends_to"`
	Account          *ChannelAccount   `json:"account"`
	Quality          *string           `json:"quality"`
	Limits           *ChannelLimits    `json:"limits"`
	Health           *ChannelHealth    `json:"health"`
	Rules            *ChannelRules     `json:"rules"`
	Alerts           []json.RawMessage `json:"alerts"`
	WhatsApp         *ChannelWhatsApp  `json:"whatsapp"`
}

// ChannelAccount is the account behind a channel.
type ChannelAccount struct {
	Address string  `json:"address"`
	Name    *string `json:"name"`
	URL     *string `json:"url"`
}

// ChannelLimits are a channel's sending limits.
type ChannelLimits struct {
	NewCustomersPerDay  int  `json:"new_customers_per_day"`
	NewCustomersLast24h *int `json:"new_customers_last_24h"`
	MessagesPerSecond   int  `json:"messages_per_second"`
}

// ChannelHealth is Meta's verdict on a WhatsApp number: whether it can send, and why not. Nil on other channels.
type ChannelHealth struct {
	// Status is available, limited or blocked, nil until Meta is first asked.
	Status *string `json:"status"`
	// Reasons puts what blocks first, and is empty when all is well.
	Reasons    []ChannelHealthReason `json:"reasons"`
	NameStatus *string               `json:"name_status"`
	CheckedAt  *string               `json:"checked_at"`
}

// ChannelHealthReason is one reason a number sends with limits or not at all.
type ChannelHealthReason struct {
	// Part is number, account, business or app.
	Part string `json:"part"`
	// Status is limited or blocked.
	Status string `json:"status"`
	// Cause is payment_failed or display_name_not_approved when Airbox knows it, nil otherwise. More may come.
	Cause *string `json:"cause"`
}

// ChannelRules are what a channel allows.
type ChannelRules struct {
	FreeTextWindowHours int      `json:"free_text_window_hours"`
	Templates           bool     `json:"templates"`
	Receipts            []string `json:"receipts"`
}

// ChannelWhatsApp holds the WhatsApp-only facts of a channel.
type ChannelWhatsApp struct {
	SharedWithPhoneApp bool `json:"shared_with_phone_app"`
}

// Contact is a customer of yours, with their channel and consent state.
type Contact struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Phone       *string `json:"phone"`
	InstagramID *string `json:"instagram_id"`
	// Channel is the channel the customer last wrote on: "whatsapp", "instagram" or "simulator".
	Channel       *string `json:"channel"`
	FreeTextUntil *string `json:"free_text_until"`
	Consent       bool    `json:"consent"`
	OptedOut      bool    `json:"opted_out"`
	LastMessageAt *string `json:"last_message_at"`
	CreatedAt     string  `json:"created_at"`
}

// ContactPage is one page of contacts. HasMore is true when another page follows, read it with After.
type ContactPage struct {
	Data    []Contact `json:"data"`
	HasMore bool      `json:"has_more"`
}

// ConversationMessage is one message of a conversation, in either direction. Direction is "inbound"
// or "outbound". An inbound message fills From, Name, ReceivedAt and FreeTextUntil, an outbound one
// fills To, Status, Error, SentBy and the time stamps. The content sits under Text, Template, Image,
// Video, Audio or Voice, as Type says.
type ConversationMessage struct {
	Direction string    `json:"direction"`
	ID        string    `json:"id"`
	ContactID string    `json:"contact_id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"`
	Text      *Text     `json:"text"`
	Template  *Template `json:"template"`
	Image     *Image    `json:"image"`
	Video     *Image    `json:"video"`
	Audio     *Voice    `json:"audio"`
	Voice     *Voice    `json:"voice"`

	From          string  `json:"from"`
	Name          string  `json:"name"`
	ReceivedAt    string  `json:"received_at"`
	FreeTextUntil *string `json:"free_text_until"`

	To          string          `json:"to"`
	Status      string          `json:"status"`
	Error       json.RawMessage `json:"error"`
	SentBy      string          `json:"sent_by"`
	CreatedAt   string          `json:"created_at"`
	SentAt      *string         `json:"sent_at"`
	DeliveredAt *string         `json:"delivered_at"`
	ReadAt      *string         `json:"read_at"`
}

// ConversationPage is one page of a conversation, newest first. HasMore is true when older messages remain.
type ConversationPage struct {
	Data    []ConversationMessage `json:"data"`
	HasMore bool                  `json:"has_more"`
}
