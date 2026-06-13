package query

type GetProductByIDQuery struct {
	ProductID string
}

type ListProductsQuery struct {
	Page       int
	PerPage    int
	CategoryID string
	SellerID   string
	MinPrice   float64
	MaxPrice   float64
	Search     string
	SortBy     string // "price_asc", "price_desc", "newest", "popular"
}

type ProductDTO struct {
	ID          string   `json:"id"`
	SellerID    string   `json:"seller_id"`
	CategoryID  string   `json:"category_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Currency    string   `json:"currency"`
	SKU         string   `json:"sku"`
	Stock       int      `json:"stock"`
	ImageURLs   []string `json:"image_urls"`
	Tags        []string `json:"tags"`
	Status      string   `json:"status"`
	IsAvailable bool     `json:"is_available"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

type ProductListDTO struct {
	Products   []ProductDTO `json:"products"`
	Total      int64        `json:"total"`
	Page       int          `json:"page"`
	PerPage    int          `json:"per_page"`
	TotalPages int          `json:"total_pages"`
}
