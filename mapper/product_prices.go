package mapper

import (
	krogerPriceTrackerModel "kroger-pricer-tracker-backend/model"
	krogerPriceTrackerService "kroger-pricer-tracker-backend/service"
)

func ToProductPriceRow(
	product krogerPriceTrackerModel.Product,
) krogerPriceTrackerModel.ProductPriceRow {

	row := krogerPriceTrackerModel.ProductPriceRow{
		UPC:          product.UPC,
		RegularPrice: krogerPriceTrackerService.ExtractRegularPrice(product.Items),
		PromoPrice:   krogerPriceTrackerService.ExtractPromoPrice(product.Items),
	}

	return row
}
