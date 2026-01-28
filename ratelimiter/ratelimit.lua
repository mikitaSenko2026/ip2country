local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local bucket = redis.call("HMGET", key, "t", "l")
local tokens = tonumber(bucket[1]) or capacity
local last_refill = tonumber(bucket[2]) or now

local elapsed = math.max(0, now - last_refill)

local new_tokens = elapsed * (refill_rate / 1000)
tokens = math.min(capacity, tokens + new_tokens)

local allowed = 0
if tokens >= 1 then
    tokens = tokens - 1
    allowed = 1
    last_refill = now
end

redis.call("HMSET", key, "t", tokens, "l", last_refill)
redis.call("EXPIRE", key, 10)

return {allowed}
