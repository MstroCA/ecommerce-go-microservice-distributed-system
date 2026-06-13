package notification

import (
	"github.com/rs/zerolog/log"
)

type Type string

const (
	TypeEmail Type = "email"
	TypeSMS   Type = "sms"
	TypePush  Type = "push"
)

type Message struct {
	Type      Type
	Recipient string
	Subject   string
	Body      string
	Metadata  map[string]string
}

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Send(msg Message) error {
	log.Info().
		Str("type", string(msg.Type)).
		Str("recipient", msg.Recipient).
		Str("subject", msg.Subject).
		Msg("sending notification")
	return nil
}

func (h *Handler) OnUserCreated(userID, email, name string) {
	h.Send(Message{
		Type:      TypeEmail,
		Recipient: email,
		Subject:   "Welcome to ShopGo!",
		Body:      "Hello " + name + ", welcome to our platform!",
	})
}

func (h *Handler) OnOrderCreated(orderID, email string, total float64) {
	h.Send(Message{
		Type:      TypeEmail,
		Recipient: email,
		Subject:   "Order Confirmed #" + orderID,
		Body:      "Your order has been received.",
	})
}

func (h *Handler) OnOrderShipped(orderID, email, trackingCode string) {
	h.Send(Message{
		Type:      TypeEmail,
		Recipient: email,
		Subject:   "Your order is on its way!",
		Body:      "Tracking code: " + trackingCode,
	})
}
