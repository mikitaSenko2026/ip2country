package config

const (
	PORT     = "PORT"
	LogLevel = "LOG_LEVEL"

	RateLimiterType     = "RATE_LIMITER_TYPE" // "memory" or "redis"
	RateLimitRPS        = "RATE_LIMIT_RPS"
	RedisURL            = "REDIS_URL" // required if RATE_LIMITER_TYPE=redis
	RateLimiterFailOpen = "RATE_LIMITER_FAIL_OPEN"

	DataSourceType = "DATASOURCE_TYPE"
	DataSourcePath = "DATASOURCE_PATH"
)
