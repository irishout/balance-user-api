package rates

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	Client *redis.Client
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{
		Client: client,
	}
}

func (rc *RedisCache) GetRate(ctx context.Context, currency string) (*big.Rat, error) {
	key := "fx:RUB:" + currency
	val, err := rc.Client.Get(ctx, key).Result()
	if err == redis.Nil {
		rate, err := GetRateFrankfuter(ctx, currency)
		if err != nil {
			return nil, err
		}
		err = rc.SetRate(ctx, key, rate)
		if err != nil {
			log.Println("Cannot set rate. Error:", err)
		}
		return rate, nil
	} else if err == nil {
		rate, ok := new(big.Rat).SetString(val)
		if !ok {
			return nil, fmt.Errorf("Cannot convert value to big.Rat")
		}
		if rate.Sign() <= 0 {
			return nil, fmt.Errorf("Got negative rate")
		}
		return rate, nil
	} else {
		rate, errF := GetRateFrankfuter(ctx, currency)
		if errF != nil {
			return nil, errF
		}

		log.Printf("Redis error: %v. Got rate from api", err)
		return rate, nil
	}
}

func (rc *RedisCache) SetRate(ctx context.Context, key string, val *big.Rat) error {
	err := rc.Client.Set(ctx, key, val.RatString(), 30*time.Second).Err()
	if err != nil {
		return err
	}
	return nil
}
