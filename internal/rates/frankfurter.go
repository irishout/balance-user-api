package rates

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"
)

type Rate struct {
	Rate json.Number `json:"rate"`
}

func GetRateFrankfuter(ctx context.Context, currency string) (*big.Rat, error) {
	url := "https://api.frankfurter.dev/v2/rate/rub/" + strings.ToLower(currency)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Println("Rate NewRequest error", err)
		return nil, err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)

	if err != nil {
		log.Println("Rate Response error", err)
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var res Rate
		decoder := json.NewDecoder(resp.Body)
		err := decoder.Decode(&res)
		if err != nil {
			log.Println("Rate Decoder error", err)
			return nil, err
		}
		if res.Rate == "" {
			return nil, fmt.Errorf("Frankfurter returned empty rate")
		}

		if rate, ok := new(big.Rat).SetString(res.Rate.String()); !ok {
			return nil, fmt.Errorf("invalid rate: %q", res.Rate)
		} else if rate.Sign() <= 0 {
			return nil, fmt.Errorf("Rate must be positive")
		} else {
			return rate, nil
		}

	} else {
		return nil, fmt.Errorf("Frankfurter returned HTTP %v", resp.StatusCode)
	}

}
