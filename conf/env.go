package conf

import (
	"os"
	"strconv"
)

func envString(dst *string, keys ...string) {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			*dst = value
			return
		}
	}
}

func envInt(dst *int, key string) {
	if value := os.Getenv(key); value != "" {
		*dst, _ = strconv.Atoi(value)
	}
}

func envLimit(dst *int, key string) {
	if value, err := strconv.Atoi(os.Getenv(key)); err == nil {
		*dst = value
	}
}

func envFloat(dst *float64, key string) {
	if value := os.Getenv(key); value != "" {
		*dst, _ = strconv.ParseFloat(value, 64)
	}
}

func envBool(dst *bool, key string) {
	if value := os.Getenv(key); value != "" {
		*dst, _ = strconv.ParseBool(value)
	}
}
