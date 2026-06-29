package com.paymentplatform.service;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.stereotype.Service;

import java.time.Duration;
import java.util.Optional;

/**
 * Persists the response body of idempotent POSTs in Redis keyed by the
 * client's {@code Idempotency-Key} header.
 *
 * <pre>
 *   TTL = 24h by default; first writer wins (subsequent identical requests
 *   get the cached response instead of creating a duplicate order).
 * </pre>
 */
@Service
public class IdempotencyService {

    private static final Logger log = LoggerFactory.getLogger(IdempotencyService.class);

    private final RedisTemplate<String, Object> redis;
    private final ObjectMapper objectMapper;
    private final Duration ttl;

    public IdempotencyService(RedisTemplate<String, Object> redis,
                              ObjectMapper objectMapper,
                              @Value("${idempotency.ttl-seconds:86400}") long ttlSeconds) {
        this.redis = redis;
        this.objectMapper = objectMapper;
        this.ttl = Duration.ofSeconds(ttlSeconds);
    }

    public <T> Optional<T> lookup(Class<T> type, String key) {
        if (key == null) return Optional.empty();
        Object raw = redis.opsForValue().get(redisKey(key));
        if (raw == null) return Optional.empty();
        try {
            String json = objectMapper.writeValueAsString(raw);
            return Optional.of(objectMapper.readValue(json, type));
        } catch (Exception e) {
            log.warn("Idempotency cache deserialization failed for key {}: {}", key, e.getMessage());
            redis.delete(redisKey(key));
            return Optional.empty();
        }
    }

    public <T> void store(String key, T response) {
        if (key == null) return;
        redis.opsForValue().set(redisKey(key), response, ttl);
    }

    private String redisKey(String key) {
        return "idem:" + key;
    }
}
