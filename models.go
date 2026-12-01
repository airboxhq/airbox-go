package airbox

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

// Template is an approved WhatsApp template and the values for its placeholders, in order.
type Template struct {
	Name       string   `json:"name"`
	Language   string   `json:"language"`
	Parameters []string `json:"parameters,omitempty"`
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
