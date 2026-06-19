package main

import (
	"database/sql"
	"log"

	krogerPriceTrackerConfig "kroger-price-tracker-backend/config"
	krogerPriceTrackerDatabase "kroger-price-tracker-backend/database"
	krogerPriceTrackerKroger "kroger-price-tracker-backend/kroger"
	krogerPriceTrackerMapper "kroger-price-tracker-backend/mapper"
	krogerPriceTrackerModel "kroger-price-tracker-backend/model"
)

func main() {

	krogerConfig, err := krogerPriceTrackerConfig.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	database, err := sql.Open("postgres", krogerConfig.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatal("database unreachable:", err)
	}

	accessToken := krogerPriceTrackerKroger.GetAccessToken(
		krogerConfig.ClientID,
		krogerConfig.ClientSecret,
	)

	categoryMap, err := krogerPriceTrackerDatabase.LoadCategoryUPCs(database, krogerConfig.ProductWatchlistTable)
	if err != nil {
		log.Fatal(err)
	}

	var productRows krogerPriceTrackerModel.ProductRows
	var productPriceRows krogerPriceTrackerModel.ProductPriceRows

	for category, upcLookup := range categoryMap {

		searchResponse := krogerPriceTrackerKroger.FetchProductsByCategory(
			accessToken,
			krogerConfig.LocationID,
			category,
		)

		for _, product := range searchResponse.Data {

			if _, ok := upcLookup[product.UPC]; !ok {
				continue
			}

			productRows = append(
				productRows,
				krogerPriceTrackerMapper.ToProductRow(
					product,
				),
			)

			productPriceRows = append(
				productPriceRows,
				krogerPriceTrackerMapper.ToProductPriceRow(
					product,
				),
			)
		}
	}
}
