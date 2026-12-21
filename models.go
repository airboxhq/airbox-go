package airbox

import "encoding/json"

// SendMessageParams is the body of POST /v1/messages: who, on which channel, and one kind of content.
type SendMessageParams struct {
	// To is a phone in E.164 or a WhatsApp UserID such as "KZ.13491208655302741918" for WhatsApp, or the From of the
	// customer's message for Instagram.
	To string `json:"to"`
	// Channel is "whatsapp", "instagram" or "auto".
	Channel string `json:"channel"`
	// Type is "text", "template", "image", "video", "audio", "voice", "document", "buttons", "list" or "location".
	Type     string    `json:"type"`
	Text     *Text     `json:"text,omitempty"`
	Template *Template `json:"template,omitempty"`
	Image    *Image    `json:"image,omitempty"`
	Video    *Image    `json:"video,omitempty"`
	Audio    *Voice    `json:"audio,omitempty"`
	Voice    *Voice    `json:"voice,omitempty"`
	Document *Document `json:"document,omitempty"`
	Buttons  *Buttons  `json:"buttons,omitempty"`
	List     *List     `json:"list,omitempty"`
	Location *Location `json:"location,omitempty"`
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

// Document is a document, by public link or by an uploaded file's id, with the name the customer sees.
type Document struct {
	URL      string `json:"url,omitempty"`
	MediaID  string `json:"media_id,omitempty"`
	Filename string `json:"filename,omitempty"`
	Caption  string `json:"caption,omitempty"`
}

// ButtonOption is a reply button: the ID you get back on a tap, and the Title on the button, up to 20 characters.
type ButtonOption struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Buttons is a text with 1 to 3 reply buttons. Header and Footer are optional.
type Buttons struct {
	Header  string         `json:"header,omitempty"`
	Body    string         `json:"body"`
	Footer  string         `json:"footer,omitempty"`
	Options []ButtonOption `json:"options"`
}

// ListRow is a row of a list: the ID you get back on a choice, a Title up to 24 characters and an optional Description.
type ListRow struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

// ListSection is a titled group of rows.
type ListSection struct {
	Title string    `json:"title"`
	Rows  []ListRow `json:"rows"`
}

// List is a list that opens from its Button, up to 10 rows in all. WhatsApp only.
type List struct {
	Header   string        `json:"header,omitempty"`
	Body     string        `json:"body"`
	Footer   string        `json:"footer,omitempty"`
	Button   string        `json:"button"`
	Sections []ListSection `json:"sections"`
}

// Location is a point on the map. Name and Address are optional. WhatsApp only.
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name,omitempty"`
	Address   string  `json:"address,omitempty"`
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

// SendDocumentParams is a document, by URL or MediaID. Filename and Caption are optional. An empty Channel means "auto".
type SendDocumentParams struct {
	To       string
	URL      string
	MediaID  string
	Filename string
	Caption  string
	Channel  string
}

// SendButtonsParams is a text with 1 to 3 reply buttons. A tap comes back as ButtonReply. An empty Channel means "auto".
type SendButtonsParams struct {
	To      string
	Header  string
	Body    string
	Footer  string
	Options []ButtonOption
	Channel string
}

// SendListParams is a list to choose from. A choice comes back as ListReply. An empty Channel means "auto".
type SendListParams struct {
	To       string
	Header   string
	Body     string
	Footer   string
	Button   string
	Sections []ListSection
	Channel  string
}

// SendLocationParams is a point on the map. An empty Channel means "auto".
type SendLocationParams struct {
	To        string
	Latitude  float64
	Longitude float64
	Name      string
	Address   string
	Channel   string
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
	// From is a phone in E.164 or a WhatsApp user ID.
	From    string
	Text    string
	Name    string
	Type    string
	Caption string
	// Location, ButtonReply and ListReply go with Type "location", "button_reply" and "list_reply". A tap or a
	// choice answers the last buttons or list the test key sent the number.
	Location    *Location
	ButtonReply *ButtonOption
	ListReply   *ListRow
	// ReplyTo marks a text as an answer to an Instagram story.
	ReplyTo *ReplyTo
}

// ReactionParams is a made-up customer's reaction to a message. Emoji is left empty to take a reaction back, and
// Action is "added" or "removed" and "added" when empty.
type ReactionParams struct {
	From      string
	MessageID string
	Emoji     string
	Action    string
}

// EditParams is a made-up customer's edit of a text message they wrote.
type EditParams struct {
	From      string
	MessageID string
	Text      string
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
	// From is empty for a WhatsApp customer whose number Meta does not show: answer them by UserID.
	From string `json:"from"`
	// UserID is a WhatsApp customer's user ID from Meta, which To takes in place of a number. Nil on other channels and
	// when Meta sent none.
	UserID *string `json:"user_id"`
	// Username is the customer's username without the @, nil when they have none.
	Username *string `json:"username"`
	Name     string  `json:"name"`
	Channel  string  `json:"channel"`
	Type     string  `json:"type"`
	Text     *Text   `json:"text"`
	// Voice, Audio, Image, Video and Document hold a customer's file, as Type says.
	Voice    *InboundMedia `json:"voice"`
	Audio    *InboundMedia `json:"audio"`
	Image    *InboundMedia `json:"image"`
	Video    *InboundMedia `json:"video"`
	Document *InboundMedia `json:"document"`
	// Location is a place the customer shared. ButtonReply is a tap on a button and ListReply a choice in a list.
	Location      *InboundLocation `json:"location"`
	ButtonReply   *ButtonReply     `json:"button_reply"`
	ListReply     *ListReply       `json:"list_reply"`
	ReceivedAt    string           `json:"received_at"`
	FreeTextUntil *string          `json:"free_text_until"`
	// ReplyTo is the Instagram story the message answers, nil when it answers none.
	ReplyTo *ReplyTo `json:"reply_to"`
	// EditedAt is when the customer last edited the message, nil when they never did. Text then holds the new text.
	EditedAt *string `json:"edited_at"`
}

// ReplyTo is what a message answers that is not a message of yours: an Instagram story, with Type "story". URL expires
// and is nil when Meta sent none, so save what you need from the story when the message arrives.
type ReplyTo struct {
	Type string  `json:"type"`
	ID   string  `json:"id"`
	URL  *string `json:"url"`
}

// Reaction is a customer's reaction to a message, from a message.reaction event or a test call. MessageID is nil when
// the message is not one Airbox has. Emoji is empty when Action is "removed". Channel is "whatsapp", "instagram" or
// "simulator".
type Reaction struct {
	MessageID *string `json:"message_id"`
	ContactID string  `json:"contact_id"`
	From      *string `json:"from"`
	UserID    *string `json:"user_id"`
	Username  *string `json:"username"`
	Channel   string  `json:"channel"`
	Emoji     string  `json:"emoji"`
	Action    string  `json:"action"`
	ReactedAt string  `json:"reacted_at"`
}

// Edit is a customer's edit of a message, from a message.edited event or a test call. ID is the edited message's ID.
// EditCount counts the edits of it, this one included.
type Edit struct {
	ID        string  `json:"id"`
	ContactID string  `json:"contact_id"`
	From      *string `json:"from"`
	UserID    *string `json:"user_id"`
	Username  *string `json:"username"`
	Channel   string  `json:"channel"`
	Text      string  `json:"text"`
	EditCount int     `json:"edit_count"`
	EditedAt  string  `json:"edited_at"`
}

// InboundLocation is a place a customer shared. Name, Address and URL are nil when WhatsApp gives none.
type InboundLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      *string `json:"name"`
	Address   *string `json:"address"`
	URL       *string `json:"url"`
}

// ButtonReply is a tap on your buttons or a template's. ReplyTo is the message it answers, nil when that did not go
// through Airbox.
type ButtonReply struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	ReplyTo *string `json:"reply_to"`
}

// ListReply is a choice in your list. ReplyTo is the list it answers.
type ListReply struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	ReplyTo     *string `json:"reply_to"`
}

// InboundMedia is a file a customer sent. Download it with Media.Download and MediaID before ExpiresAt.
type InboundMedia struct {
	MediaID   *string `json:"media_id"`
	MimeType  *string `json:"mime_type"`
	SHA256    *string `json:"sha256"`
	ExpiresAt *string `json:"expires_at"`
	Caption   *string `json:"caption"`
	// Filename is a document's name as the customer sent it, nil on Instagram.
	Filename *string `json:"filename"`
}

// Message is a message you sent, with its status. The content sits under the field Type names.
type Message struct {
	ID string  `json:"id"`
	To *string `json:"to"`
	// UserID is the customer's WhatsApp user ID from Meta, nil on other channels and when Meta sent none.
	UserID *string `json:"user_id"`
	// Username is the customer's username without the @, nil when they have none.
	Username  *string   `json:"username"`
	ContactID *string   `json:"contact_id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"`
	Text      *Text     `json:"text"`
	Template  *Template `json:"template"`
	Image     *Image    `json:"image"`
	Video     *Image    `json:"video"`
	Audio     *Voice    `json:"audio"`
	Voice     *Voice    `json:"voice"`
	Document  *Document `json:"document"`
	Buttons   *Buttons  `json:"buttons"`
	List      *List     `json:"list"`
	Location  *Location `json:"location"`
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
	// FreeReplies is the month's free replies, nil until Meta has sent the month's figures.
	FreeReplies *ChannelFreeReplies `json:"free_replies"`
}

// ChannelFreeReplies are a WhatsApp number's free replies for the month, as Meta counted them.
type ChannelFreeReplies struct {
	// Used is the replies the number has sent this month, as Meta counted them at AsOf.
	Used int `json:"used"`
	// Limit is the replies a month Meta lets through free for each number.
	Limit int `json:"limit"`
	// Month is the month counted, YYYY-MM.
	Month string `json:"month"`
	// RunsOutOn is the day (YYYY-MM-DD) the free replies run out at the pace of the last 7 full days, nil when they last the month, are gone already or there is no pace to go by.
	RunsOutOn *string `json:"runs_out_on"`
	// AsOf is when Meta's figures were last fetched. Replies since then are not counted.
	AsOf *string `json:"as_of"`
}

// ChannelHealthReason is one reason a number sends with limits or not at all.
type ChannelHealthReason struct {
	// Part is number, account, business or app.
	Part string `json:"part"`
	// Status is limited or blocked.
	Status string `json:"status"`
	// Cause is payment_failed, display_name_not_approved or business_not_verified when Airbox knows it, nil otherwise. More may come.
	Cause *string `json:"cause"`
}

// ChannelRules are what a channel allows.
type ChannelRules struct {
	FreeTextWindowHours int  `json:"free_text_window_hours"`
	Templates           bool `json:"templates"`
	// Types are the values of Type the channel takes. Another gets type_unsupported.
	Types    []string `json:"types"`
	Receipts []string `json:"receipts"`
}

// ChannelWhatsApp holds the WhatsApp-only facts of a channel.
type ChannelWhatsApp struct {
	SharedWithPhoneApp bool `json:"shared_with_phone_app"`
}

// Contact is a customer of yours, with their channel and consent state.
type Contact struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Phone is nil for a customer known only on Instagram or by a WhatsApp UserID.
	Phone *string `json:"phone"`
	// UserID is the customer's WhatsApp user ID from Meta, which To takes in place of a number. Nil when Meta sent none.
	UserID *string `json:"user_id"`
	// Username is the customer's username without the @, nil when they have none.
	Username    *string `json:"username"`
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
// fills To, Status, Error, SentBy and the time stamps. The content sits under the field Type names.
type ConversationMessage struct {
	Direction   string           `json:"direction"`
	ID          string           `json:"id"`
	ContactID   string           `json:"contact_id"`
	Channel     string           `json:"channel"`
	Type        string           `json:"type"`
	Text        *Text            `json:"text"`
	Template    *Template        `json:"template"`
	Image       *Image           `json:"image"`
	Video       *Image           `json:"video"`
	Audio       *Voice           `json:"audio"`
	Voice       *Voice           `json:"voice"`
	Document    *Document        `json:"document"`
	Buttons     *Buttons         `json:"buttons"`
	List        *List            `json:"list"`
	Location    *InboundLocation `json:"location"`
	ButtonReply *ButtonReply     `json:"button_reply"`
	ListReply   *ListReply       `json:"list_reply"`

	From          string   `json:"from"`
	UserID        *string  `json:"user_id"`
	Username      *string  `json:"username"`
	Name          string   `json:"name"`
	ReceivedAt    string   `json:"received_at"`
	FreeTextUntil *string  `json:"free_text_until"`
	ReplyTo       *ReplyTo `json:"reply_to"`
	EditedAt      *string  `json:"edited_at"`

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

// ConnectLinkParams is the body of POST /v1/connect_link. Fields left empty are not sent.
type ConnectLinkParams struct {
	// Language is the language of the link's page, "ru" or "en". The workspace owner's language when left out.
	Language string `json:"language,omitempty"`
	// Phone fills in Meta's signup for the new number.
	Phone *ConnectLinkPhone `json:"phone,omitempty"`
	// Business fills in the client's business portfolio at Meta.
	Business *ConnectLinkBusiness `json:"business,omitempty"`
}

// ConnectLinkPhone is the profile of the new number. Meta takes DisplayName, Category and Description together, so send all three or none.
type ConnectLinkPhone struct {
	// DisplayName is the number's name in WhatsApp, up to 75 characters.
	DisplayName string `json:"display_name,omitempty"`
	// Category is APPAREL, AUTO, BEAUTY, EDU, ENTERTAIN, EVENT_PLAN, FINANCE, GOVT, GROCERY, HEALTH, HOTEL, NONPROFIT, OTHER, PROF_SERVICES, RESTAURANT, RETAIL or TRAVEL. Needed with DisplayName.
	Category string `json:"category,omitempty"`
	// Description is what the business does, up to 512 characters. Needed with DisplayName.
	Description string `json:"description,omitempty"`
}

// ConnectLinkBusiness is the client's business portfolio at Meta, or the details to make one.
type ConnectLinkBusiness struct {
	// ID is the id of an existing portfolio, 6 to 20 digits. With it, the other fields are left out.
	ID string `json:"id,omitempty"`
	// Name is the name of the portfolio made for a new client, up to 75 characters. Needed with Email and Website, unless ID is given.
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	// Website is an http or https link of up to 256 characters.
	Website string `json:"website,omitempty"`
	// Country is KZ, RU, UZ, KG, TJ, TM, AZ, AM, GE, BY, UA, MD, TR, AE, DE, GB or US, or "auto" to take it from Phone. KZ when neither is given.
	Country string `json:"country,omitempty"`
	// Phone is the business's phone in E.164, up to 32 characters.
	Phone string `json:"phone,omitempty"`
}

// ConnectLink is the page where a client connects WhatsApp and Instagram.
type ConnectLink struct {
	// URL is the address to send the client. It works until ExpiresAt.
	URL string `json:"url"`
	// ExpiresAt is when the link stops working, 7 days after it was made.
	ExpiresAt string `json:"expires_at"`
	// ConnectedChannels are the channels the client connected through the link, "whatsapp" and "instagram". Empty until one connects.
	ConnectedChannels []string `json:"connected_channels"`
	CreatedAt         string   `json:"created_at"`
}

// GoLiveStep is one step to going live.
type GoLiveStep struct {
	// Step is "claim", "webhook", "live_key", "channel", "first_message" or "payment".
	Step string `json:"step"`
	// By says who takes the step: "agent" at Endpoint, "person" at URL.
	By          string `json:"by"`
	Done        bool   `json:"done"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// Page is the name of the page at URL. A person's step only.
	Page string `json:"page"`
	// URL is the page where the person does it. A person's step only.
	URL *string `json:"url"`
	// Endpoint is what the agent calls for it. An agent's step only.
	Endpoint *string `json:"endpoint"`
}

// WorkspaceRef names a workspace.
type WorkspaceRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CurrentWorkspace is the workspace a key works in and what is left before it goes live, from GET /v1/workspace.
type CurrentWorkspace struct {
	Workspace WorkspaceRef `json:"workspace"`
	// ClaimBy is when the workspace goes unless a person claims it. Nil once claimed and for any other workspace.
	ClaimBy  *string      `json:"claim_by"`
	Live     bool         `json:"live"`
	ToGoLive []GoLiveStep `json:"to_go_live"`
}

// WorkspaceState is a workspace of the account with what is left before it goes live.
type WorkspaceState struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Live     bool         `json:"live"`
	ToGoLive []GoLiveStep `json:"to_go_live"`
}

// WorkspaceDetail is one workspace with its channels, as GET /v1/channels lists them for a live key.
type WorkspaceDetail struct {
	WorkspaceState
	Channels []Channel `json:"channels"`
}

// NewWorkspaceKey is a key of a new workspace.
type NewWorkspaceKey struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Mode is "live" or "test".
	Mode string `json:"mode"`
	// Key is the key itself, shown this once.
	Key       string `json:"key"`
	CreatedAt string `json:"created_at"`
}

// WorkspaceKeys are the first keys of a new workspace.
type WorkspaceKeys struct {
	Live NewWorkspaceKey `json:"live"`
	Test NewWorkspaceKey `json:"test"`
}

// CreatedWorkspace is a workspace just made.
type CreatedWorkspace struct {
	WorkspaceState
	// Keys are the workspace's live and test keys, shown this once. Nil when an idempotency key replays the call.
	Keys *WorkspaceKeys `json:"keys"`
}

// AccountInfo is the account an account key belongs to.
type AccountInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	// Workspaces is how many workspaces the account runs on the API plan.
	Workspaces int `json:"workspaces"`
	// Webhook is the one webhook address the account's workspaces share.
	Webhook AccountWebhook `json:"webhook"`
	// Balance is the account's wallet balance. Nil while the wallet is off.
	Balance *AccountBalance `json:"balance,omitempty"`
}

// AccountBalance is the wallet balance of an account.
type AccountBalance struct {
	// Amount is in the currency's minor units.
	Amount int64 `json:"amount"`
	// Currency is the ISO code, such as "KZT".
	Currency string `json:"currency"`
}

// AccountWebhook is the webhook address the account's workspaces share.
type AccountWebhook struct {
	// URL is nil until one is set.
	URL    *string  `json:"url"`
	Events []string `json:"events"`
}
