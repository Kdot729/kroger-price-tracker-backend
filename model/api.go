package model

type ProductBase struct {
	ProductID   string `json:"productId"`
	UPC         string `json:"upc"`
	Description string `json:"description"`
	Brand       string `json:"brand"`
}

type Product struct {
	ProductBase
	Items ProductItems `json:"items"`
}

type Products []Product

type ProductItem struct {
	Price Price `json:"price"`
}

type ProductItems []ProductItem

type Price struct {
	Regular *float64 `json:"regular"`
	Promo   *float64 `json:"promo"`
}

type ProductSearchResponse struct {
	Data Products `json:"data"`
}
