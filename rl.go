package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	refillRate = 5
	tokenLimit = 10
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func allowRequest(ctx context.Context, rdb *redis.Client, key string) (bool, error) {
	data, err := rdb.HGetAll(ctx, key).Result()

	if err != nil {
		return false, nil
	}

	timenow := time.Now().Unix()
	var tokens int
	var lastRefill int64
	if len(data) <= 0 {
		rdb.HSet(ctx, key, "prevtime", timenow, "prevtokens", tokenLimit-1)
		return true, nil
	} else {
		tokens, _ = strconv.Atoi(data["prevtokens"])
		lastRefill, _ = strconv.ParseInt(data["prevtime"], 10, 64)

		timeElapsed := timenow - lastRefill
		TokensGenerated := int(timeElapsed) * refillRate

		tokens = min(tokenLimit, TokensGenerated+tokens)
		if TokensGenerated == 0 {
			timenow = lastRefill
		}
	}

	tokens--

	if tokens >= 0 {
		rdb.HSet(ctx, key, "prevtime", timenow, "prevtokens", tokens)
		return true, nil
	}

	return false, nil

}

type RateLimiter struct {
	next LoadBalancer
	rdb  *redis.Client
}

func (RL RateLimiter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "You are now inside the rate limiter middleware")

	// userID := r.Header.Get("X-User-ID")
	key := "rate:" + r.Method + ":" + r.URL.Path
	// if userID == "" {
	// 	http.Error(w, "Missing X-User-ID", http.StatusBadRequest)
	// 	return
	// }
	allowed, _ := allowRequest(r.Context(), RL.rdb, key)

	if !allowed {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte("You have been RATE LIMITED"))
		return
	}

	RL.next.ServeHTTP(w, r)

}
