package rates

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Rate struct {
	Rate json.Number `json:"rate"`
}

func GetRate(ctx context.Context) (json.Number, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.frankfurter.dev/v2/rate/rub/usd", nil)
	if err != nil {
		log.Println("Rate NewRequest error", err)
		return "", err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)

	if err != nil {
		log.Println("Rate Response error", err)
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var res Rate
		decoder := json.NewDecoder(resp.Body)
		err := decoder.Decode(&res)
		if err != nil {
			log.Println("Rate Decoder error", err)
			return "", err
		}

		if r, err := res.Rate.Float64(); err == nil && r > 0 {
			return res.Rate, nil
		} else if r <= 0 {
			return "", fmt.Errorf("Rate must be positive")
		} else {
			return "", fmt.Errorf("Cannot convert rate to float64. Error: %v", err)
		}

	} else {
		return "", fmt.Errorf("Frankfurter returned HTTP %v", resp.StatusCode)
	}

}
