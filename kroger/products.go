package kroger

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	krogerPriceTrackerModel "kroger-pricer-tracker-backend/model"
)

func FetchProductsByCategory(
	accessToken string,
	locationID string,
	category string,
) krogerPriceTrackerModel.ProductSearchResponse {

	var productSearchResponse krogerPriceTrackerModel.ProductSearchResponse

	start := 0
	limit := 50

	for {

		krogerUrl := fmt.Sprintf(
			"https://api.kroger.com/v1/products?filter.term=%s&filter.locationId=%s&filter.limit=%d&filter.start=%d",
			url.QueryEscape(category),
			locationID,
			limit,
			start,
		)

		request, err := http.NewRequest("GET", krogerUrl, nil)
		if err != nil {
			panic(err)
		}

		request.Header.Set(
			"Authorization",
			"Bearer "+accessToken,
		)

		request.Header.Set(
			"Accept",
			"application/json",
		)

		response, err := http.DefaultClient.Do(request)
		if err != nil {
			panic(err)
		}

		body, err := io.ReadAll(response.Body)
		response.Body.Close()

		if err != nil {
			panic(err)
		}

		var result krogerPriceTrackerModel.ProductSearchResponse

		if err := json.Unmarshal(body, &result); err != nil {
			fmt.Printf("unmarshal error: %v\n", err)
			panic(err)
		}

		if len(result.Data) == 0 {
			break
		}

		productSearchResponse.Data = append(
			productSearchResponse.Data,
			result.Data...,
		)

		if len(result.Data) < limit {
			break
		}

		start += limit
	}

	return productSearchResponse
}
