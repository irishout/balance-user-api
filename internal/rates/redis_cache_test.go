package rates

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
)

type redisProcessHook struct {
	process redis.ProcessHook
}

func (h redisProcessHook) DialHook(redis.DialHook) redis.DialHook {
	return func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("unexpected Redis connection in test")
	}
}

func (h redisProcessHook) ProcessHook(redis.ProcessHook) redis.ProcessHook {
	return h.process
}

func (h redisProcessHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRedisCacheGetRate(t *testing.T) {
	const key = "fx:RUB:USD"
	tests := []struct {
		name         string
		cachedRate   string
		redisErr     error
		wantRate     string
		wantRequests int
		wantCommands []string
	}{
		{
			name: "cache hit", cachedRate: "7/500", wantRate: "7/500",
			wantCommands: []string{"get"},
		},
		{
			name: "cache miss fetches and caches rate with TTL", redisErr: redis.Nil, wantRate: "3/200",
			wantRequests: 1, wantCommands: []string{"get", "set"},
		},
		{
			name: "Redis unavailable falls back to Frankfurter", redisErr: errors.New("Redis unavailable"), wantRate: "3/200",
			wantRequests: 1, wantCommands: []string{"get"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var commands []string
			client := redis.NewClient(&redis.Options{})
			t.Cleanup(func() { _ = client.Close() })
			client.AddHook(redisProcessHook{process: func(_ context.Context, cmd redis.Cmder) error {
				commands = append(commands, cmd.Name())
				args := cmd.Args()
				if len(args) < 2 || args[1] != key {
					t.Fatalf("Redis arguments = %v, want key %q", args, key)
				}
				switch cmd := cmd.(type) {
				case *redis.StringCmd:
					cmd.SetVal(tc.cachedRate)
					cmd.SetErr(tc.redisErr)
					return tc.redisErr
				case *redis.StatusCmd:
					if len(args) != 5 || args[2] != "3/200" || (args[3] != "ex" && args[3] != "px") {
						t.Fatalf("Redis SET arguments = %v, want rate 3/200 with expiration", args)
					}
					if ttl, ok := args[4].(int64); !ok || ttl <= 0 {
						t.Errorf("Redis SET expiration = %v, want a positive TTL", args[4])
					}
					cmd.SetVal("OK")
					return nil
				default:
					t.Errorf("unexpected Redis command %v", args)
					return errors.New("unexpected Redis command")
				}
			}})

			requests := 0
			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			http.DefaultTransport = roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				requests++
				if req.Method != http.MethodGet || req.URL.String() != "https://api.frankfurter.dev/v2/rate/rub/usd" {
					t.Errorf("unexpected Frankfurter request %s %s", req.Method, req.URL)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"rate":0.015}`)),
				}, nil
			})

			rate, err := NewRedisCache(client).GetRate(t.Context(), "USD")
			if err != nil {
				t.Fatalf("GetRate: %v", err)
			}
			if rate == nil || rate.RatString() != tc.wantRate {
				t.Errorf("rate = %v, want %s", rate, tc.wantRate)
			}
			if requests != tc.wantRequests {
				t.Errorf("Frankfurter requests = %d, want %d", requests, tc.wantRequests)
			}
			if !slices.Equal(commands, tc.wantCommands) {
				t.Errorf("Redis commands = %v, want %v", commands, tc.wantCommands)
			}
		})
	}
}
