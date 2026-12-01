# Airbox Go SDK

WhatsApp and Instagram messages through one REST API, from Go.

> Early release (0.1.0): sending and reading messages. Media, templates, consent and channels come next.

## Install

```bash
go get github.com/airboxhq/airbox-go
```

Go 1.21 or newer. No dependencies.

## Send a message

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/airboxhq/airbox-go"
)

func main() {
	client := airbox.NewClient(os.Getenv("WHATSAPP_API_KEY"))

	data, err := client.Messages.Send(context.Background(), &airbox.SendMessageParams{
		To:      "+77011234567",
		Channel: "whatsapp",
		Type:    "text",
		Text:    &airbox.Text{Body: "Your order is ready"},
	}, airbox.WithIdempotencyKey("order-1042"))
	if err != nil {
		panic(err)
	}

	fmt.Println(data)
}
```

A test key sends to the simulator, so you can try every call before connecting a number.

## Read a message back

```go
message, err := client.Messages.Get(context.Background(), data["id"].(string))
```

## Errors

A refused request returns an `*airbox.Error` with the API's own `Code` and the `RequestID` to quote to support:

```go
var refusal *airbox.Error
if errors.As(err, &refusal) {
	fmt.Println(refusal.Code, refusal.RequestID)
}
```

## License

MIT
