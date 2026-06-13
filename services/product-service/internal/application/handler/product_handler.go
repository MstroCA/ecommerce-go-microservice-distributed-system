package handler

import (
	"context"
	"fmt"
	"math"

	"github.com/ecommerce/product-service/internal/application/command"
	"github.com/ecommerce/product-service/internal/application/query"
	"github.com/ecommerce/product-service/internal/domain/entity"
	"github.com/ecommerce/product-service/internal/domain/event"
	"github.com/ecommerce/product-service/internal/domain/repository"
	"github.com/ecommerce/product-service/internal/infrastructure/messaging/kafka"
	"github.com/ecommerce/product-service/pkg/apperrors"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type ProductCommandHandler struct {
	productRepo   repository.ProductRepository
	eventProducer *kafka.Producer
}

type ProductQueryHandler struct {
	productRepo repository.ProductRepository
}

func NewProductCommandHandler(repo repository.ProductRepository, producer *kafka.Producer) *ProductCommandHandler {
	return &ProductCommandHandler{productRepo: repo, eventProducer: producer}
}

func NewProductQueryHandler(repo repository.ProductRepository) *ProductQueryHandler {
	return &ProductQueryHandler{productRepo: repo}
}

func (h *ProductCommandHandler) Create(ctx context.Context, cmd command.CreateProductCommand) (*command.CreateProductResult, error) {
	ctx, span := otel.Tracer("product-service").Start(ctx, "ProductCommandHandler.Create")
	defer span.End()

	sellerID, err := uuid.Parse(cmd.SellerID)
	if err != nil {
		return nil, apperrors.ErrBadRequest("invalid seller_id")
	}
	categoryID, err := uuid.Parse(cmd.CategoryID)
	if err != nil {
		return nil, apperrors.ErrBadRequest("invalid category_id")
	}

	product := entity.NewProduct(sellerID, categoryID, cmd.Name, cmd.Description, cmd.SKU, cmd.Price)
	product.Currency = cmd.Currency
	product.Stock = cmd.Stock
	product.ImageURLs = cmd.ImageURLs
	product.Tags = cmd.Tags

	if err := h.productRepo.Create(ctx, product); err != nil {
		log.Error().Err(err).Str("sku", cmd.SKU).Msg("failed to create product")
		return nil, apperrors.ErrInternal(err)
	}

	evt := &event.ProductCreatedEvent{
		BaseEvent: event.BaseEvent{
			EventID:   uuid.New().String(),
			EventType: event.TopicProductCreated,
		},
		ProductID:  product.ID.String(),
		SellerID:   product.SellerID.String(),
		CategoryID: product.CategoryID.String(),
		Name:       product.Name,
		Price:      product.Price,
		Currency:   product.Currency,
		Stock:      product.Stock,
	}
	if err := h.eventProducer.Publish(ctx, event.TopicProductCreated, product.ID.String(), evt); err != nil {
		log.Warn().Err(err).Str("product_id", product.ID.String()).Msg("failed to publish product.created")
	}

	span.SetAttributes(attribute.String("product.id", product.ID.String()))
	log.Info().Str("product_id", product.ID.String()).Str("sku", product.SKU).Msg("product created")

	return &command.CreateProductResult{ProductID: product.ID.String(), SKU: product.SKU}, nil
}

func (h *ProductQueryHandler) GetByID(ctx context.Context, q query.GetProductByIDQuery) (*query.ProductDTO, error) {
	id, err := uuid.Parse(q.ProductID)
	if err != nil {
		return nil, apperrors.ErrBadRequest("invalid product ID")
	}

	p, err := h.productRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toProductDTO(p), nil
}

func (h *ProductQueryHandler) List(ctx context.Context, q query.ListProductsQuery) (*query.ProductListDTO, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 || q.PerPage > 100 {
		q.PerPage = 20
	}

	filter := repository.ProductFilter{Search: q.Search, Status: entity.ProductStatusActive}

	if q.CategoryID != "" {
		id, err := uuid.Parse(q.CategoryID)
		if err == nil {
			filter.CategoryID = &id
		}
	}
	if q.MinPrice > 0 {
		filter.MinPrice = &q.MinPrice
	}
	if q.MaxPrice > 0 {
		filter.MaxPrice = &q.MaxPrice
	}

	result, err := h.productRepo.List(ctx, filter, q.Page, q.PerPage)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	dtos := make([]query.ProductDTO, 0, len(result.Products))
	for _, p := range result.Products {
		dtos = append(dtos, *toProductDTO(p))
	}

	totalPages := int(math.Ceil(float64(result.Pagination.Total) / float64(q.PerPage)))

	return &query.ProductListDTO{
		Products:   dtos,
		Total:      result.Pagination.Total,
		Page:       q.Page,
		PerPage:    q.PerPage,
		TotalPages: totalPages,
	}, nil
}

func toProductDTO(p *entity.Product) *query.ProductDTO {
	return &query.ProductDTO{
		ID:          p.ID.String(),
		SellerID:    p.SellerID.String(),
		CategoryID:  p.CategoryID.String(),
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Currency:    p.Currency,
		SKU:         p.SKU,
		Stock:       p.Stock,
		ImageURLs:   p.ImageURLs,
		Tags:        p.Tags,
		Status:      string(p.Status),
		IsAvailable: p.IsAvailable(),
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
