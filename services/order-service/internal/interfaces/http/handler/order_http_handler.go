package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ecommerce/order-service/internal/application/command"
	apphandler "github.com/ecommerce/order-service/internal/application/handler"
	"github.com/ecommerce/order-service/pkg/apperrors"
)

type OrderHTTPHandler struct {
	handler *apphandler.OrderHandler
}

func NewOrderHTTPHandler(h *apphandler.OrderHandler) *OrderHTTPHandler {
	return &OrderHTTPHandler{handler: h}
}

type createOrderRequest struct {
	Items []struct {
		ProductID string  `json:"product_id" binding:"required"`
		Name      string  `json:"name"       binding:"required"`
		SKU       string  `json:"sku"`
		Price     float64 `json:"price"      binding:"required,gt=0"`
		Quantity  int     `json:"quantity"   binding:"required,min=1"`
	} `json:"items" binding:"required,min=1"`
	ShippingAddress struct {
		FullName   string `json:"full_name"   binding:"required"`
		Street     string `json:"street"      binding:"required"`
		City       string `json:"city"        binding:"required"`
		State      string `json:"state"`
		PostalCode string `json:"postal_code" binding:"required"`
		Country    string `json:"country"     binding:"required"`
		Phone      string `json:"phone"`
	} `json:"shipping_address" binding:"required"`
	Notes string `json:"notes"`
}

func (h *OrderHTTPHandler) CreateOrder(c *gin.Context) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	items := make([]command.OrderItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = command.OrderItemInput{
			ProductID: item.ProductID,
			Name:      item.Name,
			SKU:       item.SKU,
			Price:     item.Price,
			Quantity:  item.Quantity,
		}
	}

	cmd := command.CreateOrderCommand{
		UserID: userIDStr.(string),
		Items:  items,
		ShippingAddress: command.ShippingAddressInput{
			FullName:   req.ShippingAddress.FullName,
			Street:     req.ShippingAddress.Street,
			City:       req.ShippingAddress.City,
			State:      req.ShippingAddress.State,
			PostalCode: req.ShippingAddress.PostalCode,
			Country:    req.ShippingAddress.Country,
			Phone:      req.ShippingAddress.Phone,
		},
		Notes: req.Notes,
	}

	result, err := h.handler.CreateOrder(c.Request.Context(), cmd)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": result})
}

func (h *OrderHTTPHandler) GetOrder(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	order, err := h.handler.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": order})
}

func (h *OrderHTTPHandler) ListMyOrders(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	result, err := h.handler.ListUserOrders(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": result})
}

func handleError(c *gin.Context, err error) {
	if appErr, ok := err.(*apperrors.AppError); ok {
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
