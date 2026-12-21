# Airbox Go SDK

Send WhatsApp and Instagram messages with [Airbox](https://airboxhq.dev) from Go: one REST API for both.

The [docs](https://airboxhq.dev/docs) cover the API, [this SDK's page](https://airboxhq.dev/docs/sdks/go) shows every call in it with its endpoint, and [llms-full.txt](https://airboxhq.dev/llms-full.txt) gives a coding agent the whole API in one file.

> Version 0.12.0: the whole API, the account's wallet balance, connect links, the workspace and its go-live steps, the account key for setting up workspaces, reactions, edits and Instagram story replies, WhatsApp customers who share no number reached by their user ID, and webhook verification with typed events that say test or live and carry their id. Messages, templates, media, contacts and their conversations, consent, channels, test calls and webhooks.

## Install

```bash
go get github.com/airboxhq/airbox-go
```

Go 1.21 or newer. No dependencies.

## Make the client

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/airboxhq/airbox-go"
)

func main() {
	client := airbox.NewClient(os.Getenv("AIRBOX_API_KEY"))
	ctx := context.Background()

	data, err := client.Messages.SendText(ctx, airbox.SendTextParams{
		To:   "+77011234567",
		Body: "Your order is ready",
	}, airbox.WithIdempotencyKey("order-1042"))
	if err != nil {
		panic(err)
	}

	fmt.Println(data)
}
```

A test key sends to the simulator, so you can try every call before connecting a number. `AIRBOX_BASE_URL` or `airbox.WithBaseURL` points the client at another address.

The examples below use `client` and `ctx` from this one.

## Messages

An empty `Channel` means `"auto"`: the channel the customer last wrote on. Every send takes an idempotency key as its last argument.

`To` takes a phone in E.164, a WhatsApp user ID such as `KZ.13491208655302741918` or an Instagram id. A WhatsApp customer who shares no number has an empty `From` on their message and a `UserID` to answer by:

```go
client.Messages.SendText(ctx, airbox.SendTextParams{To: *message.UserID, Body: "Thanks, we got it"})
```

A user ID that has not written yet gets `recipient_unknown`, and a message that needs a phone, such as an authentication template, gets `phone_required`.

```go
client.Messages.SendText(ctx, airbox.SendTextParams{To: "+77011234567", Body: "Hello"})
client.Messages.SendImage(ctx, airbox.SendImageParams{To: "+77011234567", URL: "https://example.com/a.jpg", Caption: "Your order"})
client.Messages.SendVideo(ctx, airbox.SendVideoParams{To: "+77011234567", MediaID: "med_123"})
client.Messages.SendAudio(ctx, airbox.SendAudioParams{To: "+77011234567", URL: "https://example.com/a.mp3"})
client.Messages.SendVoice(ctx, airbox.SendVoiceParams{To: "+77011234567", MediaID: "med_456"})
client.Messages.SendDocument(ctx, airbox.SendDocumentParams{To: "+77011234567", URL: "https://example.com/1042.pdf", Filename: "invoice-1042.pdf"})
client.Messages.SendButtons(ctx, airbox.SendButtonsParams{
	To:   "+77011234567",
	Body: "Your order is ready. When will you pick it up?",
	Options: []airbox.ButtonOption{
		{ID: "pickup-today", Title: "Today"},
		{ID: "pickup-tomorrow", Title: "Tomorrow"},
	},
})
client.Messages.SendLocation(ctx, airbox.SendLocationParams{To: "+77011234567", Latitude: 43.238949, Longitude: 76.889709, Name: "Pickup point"})
```

A tap comes back in `message.received` as `ButtonReply`, with your `ID` and the message it answers in `ReplyTo`. `SendList` sends a list, and a choice comes back as `ListReply`. Lists and locations go on WhatsApp only.

`Send` takes the full body when you want it, and `Get` reads a message back with its status:

```go
message, err := client.Messages.Get(ctx, data["id"].(string))
```

## Templates

```go
templates, err := client.Templates.List(ctx)

data, err := client.Templates.Send(ctx, "order_ready", airbox.SendTemplateParams{
	To:         "+77011234567",
	Language:   "ru",
	Parameters: []string{"Asel", "1042"},
})
```

`Parameters` is a `[]string` for numbered placeholders or a `map[string]string` for named ones. Templates go out on WhatsApp.

## Media

```go
file, _ := os.Open("photo.jpg")
defer file.Close()

media, err := client.Media.Upload(ctx, file, airbox.UploadParams{Filename: "photo.jpg", ContentType: "image/jpeg"})

bytes, err := client.Media.Download(ctx, media.ID)
```

Send the file by its id with `MediaID: media.ID`.

## Contacts

List contacts, find one by phone, read one and read its conversation, newest first. A list answers a page with `Data` and `HasMore`. Pass the last `ID` as `After` for the next page. Zero values in the params are left out of the request.

```go
page, err := client.Contacts.List(ctx, airbox.ListContactsParams{Phone: "+77011234567"})
page, err = client.Contacts.List(ctx, airbox.ListContactsParams{Limit: 50, After: "0199c5e2-1f0a-7a42-8d1e-5b7c9a2e4f10"})

contact, err := client.Contacts.Get(ctx, "0199c5e2-1f0a-7a42-8d1e-5b7c9a2e4f10")

messages, err := client.Contacts.ListMessages(ctx, contact.ID, airbox.ListMessagesParams{Limit: 50})
```

Each conversation message has a `Direction`, `"inbound"` or `"outbound"`.

Consent:

```go
consent, err := client.Contacts.GrantConsent(ctx, "+77011234567")
consent, err = client.Contacts.WithdrawConsent(ctx, "+77011234567")
```

## Channels

On a WhatsApp number, `Health.FreeReplies` holds the month's free replies: `Used`, `Limit`, `Month`, `RunsOutOn` and `AsOf`. It is nil until Meta has sent the month's figures.

```go
channels, err := client.Channels.List(ctx)
```

## Connect link

```go
link, err := client.ConnectLink.Create(ctx, airbox.ConnectLinkParams{
	Language: "en",
	Phone:    &airbox.ConnectLinkPhone{DisplayName: "Smile Clinic", Category: "HEALTH", Description: "Dental clinic in Almaty"},
	Business: &airbox.ConnectLinkBusiness{Name: "Smile Clinic LLP", Email: "hello@smile.kz", Website: "https://smile.kz", Country: "KZ"},
}, airbox.WithIdempotencyKey("client-1042"))
fmt.Println(link.URL, link.ExpiresAt, link.ConnectedChannels)

open, err := client.ConnectLink.Get(ctx)
err = client.ConnectLink.Revoke(ctx)
```

Send the `URL` to your client. They connect WhatsApp and Instagram on that page, and `channel.updated` tells you when a channel connects. The link works for 7 days and replaces the open one. It needs a live key. `Get` returns the error `not_found` when no link is open, and `Revoke` returns only an error. The same idempotency key within 24 hours returns the first link. Meta takes `Phone.DisplayName`, `Phone.Category` and `Phone.Description` together, so send all three or none.

## Workspace

```go
current, err := client.Workspace.Get(ctx)
fmt.Println(current.Workspace.Name, current.Live, current.ToGoLive)
```

The workspace the key works in and the steps left before it goes live.

## Account key

An account key, `abx_acct_...`, sets up workspaces and their connect links for your clients. It sends no messages. `airbox.NewAccount` takes it and `airbox.NewClient` refuses it, the other way round for a workspace key. A refused key makes every call return an `*airbox.Error` with the API's own code and send nothing: `workspace_key_required` when `NewClient` gets an account key, `account_key_required` when `NewAccount` gets a workspace key, and `unauthenticated` for an empty key.

```go
account := airbox.NewAccount(os.Getenv("AIRBOX_ACCOUNT_KEY"))

info, err := account.Get(ctx)
workspaces, err := account.Workspaces.List(ctx)
detail, err := account.Workspaces.Get(ctx, workspaces[0].ID)

created, err := account.Workspaces.Create(ctx, "Smile Clinic", airbox.WithIdempotencyKey("client-1042"))
if created.Keys != nil {
	fmt.Println(created.Keys.Live.Key, created.Keys.Test.Key)
}

link, err := account.ConnectLink.Create(ctx, created.ID, airbox.ConnectLinkParams{Language: "en"}, airbox.WithIdempotencyKey("client-1042"))
_, err = account.ConnectLink.Get(ctx, created.ID)
err = account.ConnectLink.Revoke(ctx, created.ID)
```

`Keys` holds the workspace's live and test keys, shown this once. A retry with the same idempotency key and name makes no second workspace and returns it with `Keys` nil, so keep the keys from the first answer. The connect link takes the same params and returns the same `*airbox.ConnectLink` as the workspace client, with no live key needed first. `NewAccount` takes the same options as `NewClient`.

`info.Balance` is the wallet balance, `Amount` in the currency's minor units and `Currency` such as `"KZT"`. It is nil while the wallet is off.

## Test

Only a test key may write as a customer. A live key gets the error `test_key_required`.

```go
message, err := client.Test.Inbound(ctx, airbox.InboundParams{From: "+77011234567", Text: "Hello!", Name: "Asel"})
```

`ReplyTo: &airbox.ReplyTo{Type: "story", ID: "st1"}` on a text makes it an answer to an Instagram story. `client.Test.Reaction` writes a reaction and returns an `*airbox.Reaction`, `client.Test.Edit` writes an edit of a text and returns an `*airbox.Edit`:

```go
reaction, err := client.Test.Reaction(ctx, airbox.ReactionParams{From: "+77011234567", MessageID: message.ID, Emoji: "👍"})
edit, err := client.Test.Edit(ctx, airbox.EditParams{From: "+77011234567", MessageID: message.ID, Text: "Hello, world!"})
```

## Webhooks

Airbox signs every event it sends to your webhook address. `airbox.VerifyWebhook` checks the signature and the age, then returns the event typed. It needs no API key, so a receiver can use it alone. Pass the raw body exactly as received, never re-encoded JSON.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	event, err := airbox.VerifyWebhook(body, r.Header, os.Getenv("AIRBOX_WEBHOOK_SECRET"))
	if err != nil {
		var refusal *airbox.WebhookVerificationError
		if errors.As(err, &refusal) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	switch data := event.Data.(type) {
	case *airbox.InboundMessage:
		fmt.Println("from", data.From)
	case *airbox.Message:
		fmt.Println(event.Type, data.Status)
	}

	w.WriteHeader(http.StatusOK)
}
```

The secret starts with `whsec_`. An empty one reads `AIRBOX_WEBHOOK_SECRET`. `client.Webhooks.Verify` does the same from a client. An event more than 5 minutes off your clock is refused, and `airbox.WithWebhookTolerance` changes that.

A refused event returns a `*airbox.WebhookVerificationError`, so answer 400. A missing or malformed secret returns a `*airbox.WebhookConfigError`, which is your setup, so answer 500.

`event.Type` is one of these, and `event.Data` is its type:

| Type | Data |
| -- | -- |
| `message.received` | `*airbox.InboundMessage` |
| `message.reaction` | `*airbox.Reaction` |
| `message.edited` | `*airbox.Edit` |
| `message.status` | `*airbox.Message` |
| `message.refused` | `*airbox.Message` |
| `channel.updated` | `*airbox.Channel` |
| `webhook.test` | `*airbox.WebhookTest` |

`event.ID` is the `webhook-id` header, the same on every retry, so skip an ID you have handled. `event.Mode` is `airbox.ModeTest` for the simulator and the test event, `airbox.ModeLive` for real channels, so one address can hear both. It is empty on events sent before 12 December 2026.

A message on Instagram that answers a story has `ReplyTo` with the story's `ID` and `URL`, and one the customer edited has `EditedAt` and the new text. Both are nil otherwise.

A type this version does not know leaves `Data` as a `json.RawMessage`, so a new event never breaks your receiver. Answer 2xx within 5 seconds. The [webhook docs](https://airboxhq.dev/docs/webhooks) list every field.

To try a receiver on your computer, the [Airbox CLI](https://github.com/airboxhq/cli) forwards your workspace's test events to it, signed as Airbox signs them. It takes a test key from `AIRBOX_API_KEY` and saves the listen secret as `AIRBOX_WEBHOOK_SECRET` in `.env`:

```bash
npx -y @airboxhq/cli webhooks listen --forward-to http://localhost:8080/airbox/webhook
```

## Errors

A refused request returns an `*airbox.Error` with the API's own `Code`, the HTTP `Status` and the `RequestID` to quote to support:

```go
var refusal *airbox.Error
if errors.As(err, &refusal) {
	fmt.Println(refusal.Code, refusal.RequestID)
}
```

A workspace key on an account call returns `account_key_required`, and an account key on a workspace call `workspace_key_required`.

## Docs

- [Quickstart](https://airboxhq.dev/docs/quickstart): a first message in minutes.
- [Test mode](https://airboxhq.dev/docs/test-mode): try everything with a test key, no customer needed.
- [This SDK's page](https://airboxhq.dev/docs/sdks/go): every Go call with its endpoint.
- [Sending](https://airboxhq.dev/docs/sending), [templates](https://airboxhq.dev/docs/templates) and [media](https://airboxhq.dev/docs/media).
- [Webhooks](https://airboxhq.dev/docs/webhooks): events, signatures and retries.
- [Connecting a client](https://airboxhq.dev/docs/connecting): connect links and the account key for your clients' workspaces.
- [Workspaces](https://airboxhq.dev/docs/workspaces) and [going live](https://airboxhq.dev/docs/going-live).
- [Errors and retries](https://airboxhq.dev/docs/errors-retries).
- [The whole API in one file](https://airboxhq.dev/llms-full.txt) for a coding agent.

## License

MIT
