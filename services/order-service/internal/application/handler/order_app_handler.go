package handler

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	kafkago "github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"

	"github.com/ecommerce/order-service/internal/application/command"
	"github.com/ecommerce/order-service/internal/domain/entity"
	"github.com/ecommerce/order-service/internal/domain/event"
	"github.com/ecommerce/order-service/internal/domain/repository"
)

type OrderHandler struct {
	orderRepo repository.OrderRepository
	producer  *kafkago.Writer
}

func NewOrderHandler(orderRepo repository.OrderRepository, brokers []string) *OrderHandler {
	w := &kafkago.Writer{
		Addr:     kafkago.TCP(brokers...),
		Balancer: &kafkago.LeastBytes{},
	}
	return &OrderHandler{orderRepo: orderRepo, producer: w}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, cmd command.CreateOrderCommand) (*command.CreateOrderResult, error) {
	ctx, span := otel.Tracer("order-service").Start(ctx, "OrderHandler.CreateOrder")
	defer span.End()

	userID, err := uuid.Parse(cmd.UserID)
	if err != nil {
		return nil, err
	}

	items := make([]entity.OrderItem, 0, len(cmd.Items))
	for _, i := range cmd.Items {
		productID, _ := uuid.Parse(i.ProductID)
		items = append(items, entity.OrderItem{
			ProductID: productID,
			Name:      i.Name,
			SKU:       i.SKU,
			Price:     i.Price,
			Quantity:  i.Quantity,
		})
	}

	addr := entity.ShippingAddress{
		FullName:   cmd.ShippingAddress.FullName,
		Street:     cmd.ShippingAddress.Street,
		City:       cmd.ShippingAddress.City,
		State:      cmd.ShippingAddress.State,
		PostalCode: cmd.ShippingAddress.PostalCode,
		Country:    cmd.ShippingAddress.Country,
		Phone:      cmd.ShippingAddress.Phone,
	}

	order := entity.NewOrder(userID, items, addr)
	order.Notes = cmd.Notes

	if err := h.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	evt := event.NewOrderCreatedEvent(
		order.ID.String(), order.UserID.String(),
		order.TotalAmount, order.Currency, len(order.Items),
	)
	h.publishEvent(ctx, event.TopicOrderCreated, evt)

	log.Info().
		Str("order_id", order.ID.String()).
		Str("user_id", order.UserID.String()).
		Float64("total", order.TotalAmount).
		Msg("order created")

	return &command.CreateOrderResult{
		OrderID:     order.ID.String(),
		TotalAmount: order.TotalAmount,
		Currency:    order.Currency,
		Status:      string(order.Status),
	}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, orderID uuid.UUID) (*entity.Order, error) {
	return h.orderRepo.FindByID(ctx, orderID)
}

func (h *OrderHandler) ListUserOrders(ctx context.Context, userID uuid.UUID) (*repository.OrderList, error) {
	return h.orderRepo.FindByUserID(ctx, userID, 1, 20)
}

func (h *OrderHandler) publishEvent(ctx context.Context, topic string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Str("topic", topic).Msg("failed to marshal event")
		return
	}
	if err := h.producer.WriteMessages(ctx, kafkago.Message{Topic: topic, Value: data}); err != nil {
		log.Error().Err(err).Str("topic", topic).Msg("failed to publish event")
	}
}
