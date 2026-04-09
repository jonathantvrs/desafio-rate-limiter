package configs

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Conf struct {
	Port              string
	RedisHost         string
	RedisPassword     string
	RedisDB           int
	IPLimit           int
	DefaultTokenLimit int
	CustomTokenLimits map[string]int
	BlockTime         time.Duration
}

func LoadConfig() *Conf {
	_ = godotenv.Load()

	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))
	ipLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_IP", "10"))
	defaultTokenLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_TOKEN_DEFAULT", "100"))
	blockTimeMin, _ := strconv.Atoi(getEnv("BLOCK_TIME_MINUTES", "5"))

	customTokensStr := getEnv("CUSTOM_TOKEN_LIMITS", "")
	customTokenLimits := make(map[string]int)
	if customTokensStr != "" {
		pairs := strings.Split(customTokensStr, ",")
		for _, pair := range pairs {
			kv := strings.Split(pair, ":")
			if len(kv) == 2 {
				limit, err := strconv.Atoi(kv[1])
				if err == nil {
					customTokenLimits[kv[0]] = limit
				}
			}
		}
	}

	return &Conf{
		Port:              getEnv("PORT", "8080"),
		RedisHost:         getEnv("REDIS_HOST", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           redisDB,
		IPLimit:           ipLimit,
		DefaultTokenLimit: defaultTokenLimit,
		CustomTokenLimits: customTokenLimits,
		BlockTime:         time.Duration(blockTimeMin) * time.Minute,
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
