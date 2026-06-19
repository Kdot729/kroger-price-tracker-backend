package model

type ProductWatchlistRow struct {
	Category  string
	TargetUPC string
}

type ProductRow struct {
	UPC         string
	Brand       string
	Description string
}

type ProductRows []ProductRow

type ProductPriceRow struct {
	UPC          string
	RegularPrice *float64
	PromoPrice   *float64
}

type ProductPriceRows []ProductPriceRow
