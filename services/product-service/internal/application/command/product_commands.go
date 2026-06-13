package command

type CreateProductCommand struct {
	SellerID    string   `json:"seller_id"    validate:"required,uuid4"`
	CategoryID  string   `json:"category_id"  validate:"required,uuid4"`
	Name        string   `json:"name"         validate:"required,min=1,max=255"`
	Description string   `json:"description"  validate:"max=5000"`
	Price       float64  `json:"price"        validate:"required,gt=0"`
	Currency    string   `json:"currency"     validate:"required,len=3"`
	SKU         string   `json:"sku"          validate:"required,min=1,max=100"`
	Stock       int      `json:"stock"        validate:"min=0"`
	ImageURLs   []string `json:"image_urls"`
	Tags        []string `json:"tags"`
}

type CreateProductResult struct {
	ProductID string `json:"product_id"`
	SKU       string `json:"sku"`
}

type UpdateProductCommand struct {
	ProductID   string   `json:"product_id"   validate:"required,uuid4"`
	Name        string   `json:"name"         validate:"required,min=1,max=255"`
	Description string   `json:"description"  validate:"max=5000"`
	Price       float64  `json:"price"        validate:"required,gt=0"`
	ImageURLs   []string `json:"image_urls"`
	Tags        []string `json:"tags"`
}

type UpdateStockCommand struct {
	ProductID string `json:"product_id" validate:"required,uuid4"`
	Delta     int    `json:"delta"      validate:"required"`
}

type DeleteProductCommand struct {
	ProductID string `json:"product_id" validate:"required,uuid4"`
}
