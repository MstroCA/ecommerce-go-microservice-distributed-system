package handler

import (
	"errors"
	"net/http"
	"strconv"

	apphandler "github.com/ecommerce/product-service/internal/application/handler"
	"github.com/ecommerce/product-service/internal/application/command"
	"github.com/ecommerce/product-service/internal/application/query"
	"github.com/ecommerce/product-service/pkg/apperrors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type ProductHandler struct {
	cmdHandler   *apphandler.ProductCommandHandler
	queryHandler *apphandler.ProductQueryHandler
}

func NewProductHandler(cmd *apphandler.ProductCommandHandler, qry *apphandler.ProductQueryHandler) *ProductHandler {
	return &ProductHandler{cmdHandler: cmd, queryHandler: qry}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req command.CreateProductCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	result, err := h.cmdHandler.Create(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": result})
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	result, err := h.queryHandler.GetByID(c.Request.Context(), query.GetProductByIDQuery{
		ProductID: c.Param("id"),
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": result})
}

func (h *ProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	minPrice, _ := strconv.ParseFloat(c.Query("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(c.Query("max_price"), 64)

	result, err := h.queryHandler.List(c.Request.Context(), query.ListProductsQuery{
		Page:       page,
		PerPage:    perPage,
		CategoryID: c.Query("category_id"),
		Search:     c.Query("search"),
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		SortBy:     c.DefaultQuery("sort", "newest"),
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result.Products,
		"meta": gin.H{
			"total":       result.Total,
			"page":        result.Page,
			"per_page":    result.PerPage,
			"total_pages": result.TotalPages,
		},
	})
}

func handleError(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, gin.H{"success": false, "code": appErr.Code, "message": appErr.Message})
		return
	}
	log.Error().Err(err).Msg("unhandled error")
	c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "internal server error"})
}
