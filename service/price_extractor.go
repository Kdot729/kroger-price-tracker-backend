package service

import (
	krogerPriceTrackerModel "kroger-pricer-tracker-backend/model"
)

func ExtractRegularPrice(items krogerPriceTrackerModel.ProductItems) *float64 {
	if len(items) == 0 {
		return nil
	}
	return items[0].Price.Regular
}

func ExtractPromoPrice(items krogerPriceTrackerModel.ProductItems) *float64 {
	if len(items) == 0 {
		return nil
	}
	return items[0].Price.Promo
}
