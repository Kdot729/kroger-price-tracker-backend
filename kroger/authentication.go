package kroger

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	krogerPriceTrackerModel "kroger-pricer-tracker-backend/model"
)

func GetAccessToken(
	clientID string,
	clientSecret string,
) string {

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("scope", "product.compact")

	request, err := http.NewRequest(
		"POST",
		"https://api.kroger.com/v1/connect/oauth2/token",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		panic(err)
	}

	request.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	request.SetBasicAuth(clientID, clientSecret)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	body, _ := io.ReadAll(response.Body)

	var token krogerPriceTrackerModel.TokenResponse

	if err := json.Unmarshal(body, &token); err != nil {
		panic(string(body))
	}

	return token.AccessToken
}
