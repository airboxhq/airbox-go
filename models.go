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
	ID            string  `json:"id"`
	ContactID     string  `json:"contact_id"`
	From          string  `json:"from"`
	Name          string  `json:"name"`
	Channel       string  `json:"channel"`
	Type          string  `json:"type"`
	Text          *Text   `json:"text"`
	ReceivedAt    string  `json:"received_at"`
	FreeTextUntil *string `json:"free_text_until"`
}

// Channel is one of your channels with its status, limits and rules.
type Channel struct {
	Channel  string            `json:"channel"`
	Status   string            `json:"status"`
	SendsTo  string            `json:"sends_to"`
	Account  *ChannelAccount   `json:"account"`
	Quality  *string           `json:"quality"`
	Limits   *ChannelLimits    `json:"limits"`
	Rules    *ChannelRules     `json:"rules"`
	Alerts   []json.RawMessage `json:"alerts"`
	WhatsApp *ChannelWhatsApp  `json:"whatsapp"`
}

// ChannelAccount is the account behind a channel.
type ChannelAccount struct {
	Address string  `json:"address"`
	Name    *string `json:"name"`
	URL     *string `json:"url"`
}

// ChannelLimits are a channel's sending limits.
type ChannelLimits struct {
	NewCustomersPerDay int `json:"new_customers_per_day"`
	MessagesPerSecond  int `json:"messages_per_second"`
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
