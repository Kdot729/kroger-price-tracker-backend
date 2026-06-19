package mapper

import (
	krogerPriceTrackerModel "kroger-pricer-tracker-backend/model"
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
