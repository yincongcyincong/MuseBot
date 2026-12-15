package conf

import (
	"os"
	"strconv"
)

// Empty values leave the previously loaded setting intact. The first nonempty
// spelling wins when a setting has a legacy alias.
func envString(dst *string, keys ...string) {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			*dst = value
			return
		}
	}
}

// Most numeric settings use the parser's result even on error. Execution
// limits instead retain their configured values on malformed input.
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

// Media and model options accept strconv's boolean spellings. Base switches
// use literal comparisons, kept explicit at their call sites.
func envBool(dst *bool, key string) {
	if value := os.Getenv(key); value != "" {
		*dst, _ = strconv.ParseBool(value)
	}
}
