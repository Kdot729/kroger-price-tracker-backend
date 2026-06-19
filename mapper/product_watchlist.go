package mapper

import (
	krogerPriceTrackerModel "kroger-price-tracker-backend/model"
)

func ToProductWatchlistRow(
	upc string,
	category string,
) krogerPriceTrackerModel.ProductWatchlistRow {

	row := krogerPriceTrackerModel.ProductWatchlistRow{
		TargetUPC: upc,
		Category:  category,
	}

	return row
}
