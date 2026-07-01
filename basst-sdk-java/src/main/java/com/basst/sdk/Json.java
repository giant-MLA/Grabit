package com.basst.sdk;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.DeserializationFeature;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.SerializationFeature;
import com.fasterxml.jackson.datatype.jsr310.JavaTimeModule;

import java.io.IOException;
import java.io.InputStream;
import java.util.List;
import java.util.Map;

/** Tiny shared ObjectMapper + envelope helpers. */
final class Json {
    static final ObjectMapper MAPPER = new ObjectMapper()
            .registerModule(new JavaTimeModule())
            .configure(SerializationFeature.WRITE_DATES_AS_TIMESTAMPS, false)
            .configure(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES, false);

    private Json() {}

    /** Decodes the BASST {data:..., error:...} envelope. Returns data on success. */
    static <T> T decodeData(InputStream body, Class<T> t) throws IOException {
        var env = MAPPER.readValue(body, new com.fasterxml.jackson.core.type.TypeReference<Models.Envelope<Map<String, Object>>>() {});
        if (env.error() != null) {
            throw new BasstError(400, env.error().code(), env.error().message());
        }
        if (env.data() == null) return null;
        return MAPPER.convertValue(env.data(), t);
    }

    /** String overload \xE2\x80\x94 convenient when callers already have the body as a String. */
    static <T> T decodeData(String body, Class<T> t) throws IOException {
        return decodeData((InputStream) new java.io.ByteArrayInputStream(body.getBytes(java.nio.charset.StandardCharsets.UTF_8)), t);
    }

    /** Decodes the envelope as the explicit data class (T must be a Class, not a TypeReference). */
    @SuppressWarnings("unchecked")
    static <T> T decodeData(InputStream body, T defaultValue) throws IOException {
        var env = MAPPER.readValue(body, Models.Envelope.class);
        if (env.error() != null) {
            throw new BasstError(400, env.error().code(), env.error().message());
        }
        if (env.data() == null) return null;
        return (T) MAPPER.convertValue(env.data(), defaultValue.getClass());
    }

    /** Decode into List<T>. */
    static <T> List<T> decodeDataList(InputStream body, Class<T> t) throws IOException {
        var env = MAPPER.readValue(body,
                new com.fasterxml.jackson.core.type.TypeReference<Models.Envelope<List<Map<String, Object>>>>() {});
        if (env.error() != null) {
            throw new BasstError(400, env.error().code(), env.error().message());
        }
        if (env.data() == null) return List.of();
        return env.data().stream()
                .map(m -> MAPPER.convertValue(m, t))
                .toList();
    }

    static byte[] encode(Object o) throws IOException {
        return MAPPER.writeValueAsBytes(o);
    }
}
