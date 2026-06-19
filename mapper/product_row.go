package mapper

import (
	krogerPriceTrackerModel "kroger-pricer-tracker-backend/model"
)

func ToProductRow(
	product krogerPriceTrackerModel.Product,
) krogerPriceTrackerModel.ProductRow {

	row := krogerPriceTrackerModel.ProductRow{
		UPC:         product.UPC,
		Brand:       product.Brand,
		Description: product.Description,
	}

	return row
}
