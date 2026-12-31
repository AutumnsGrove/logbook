// Package push sends Web Push notifications for this install. The protocol is
// github.com/AutumnsGrove/shared-shell/webpush; this wraps it with the install's key and sender
// name.
package push

import (
	"context"
	"fmt"

	"github.com/AutumnsGrove/shared-shell/webpush"
)

// subject tells the browser makers' push services who is sending. It is a URL, not a secret.
const subject = "https://github.com/AutumnsGrove/logbook"

// Sender sends notifications for one install. Keep its key: replacing it ends every subscription.
type Sender struct{ inner *webpush.Sender }

// New reads a private key made by GenerateKey.
func New(privateKey string) (*Sender, error) {
	key, err := webpush.ParseKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("read the VAPID key: %w", err)
	}
	return &Sender{inner: &webpush.Sender{Key: key, Subject: subject}}, nil
}

// GenerateKey makes a new private key for a fresh install.
func GenerateKey() (string, error) { return webpush.GenerateKey() }

// PublicKey is the applicationServerKey the page subscribes with. It is not a secret.
func (s *Sender) PublicKey() string { return s.inner.Key.Public() }

// Send delivers one message to one subscription. A webpush.ErrGone means the phone is gone:
// delete the subscription.
func (s *Sender) Send(ctx context.Context, sub webpush.Subscription, msg webpush.Message) error {
	return s.inner.Send(ctx, sub, msg)
}
