package de.jonashackt.springbootvuejs.web;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

import java.nio.charset.Charset;

/** Writes the JSON payloads of the API. */
@ApplicationScoped
public class Json {

    private final ObjectMapper objectMapper;

    @Inject
    Json(ObjectMapper objectMapper) {
        this.objectMapper = objectMapper;
    }

    byte[] write(Object payload, Charset charset) {
        try {
            return objectMapper.writeValueAsString(payload).getBytes(charset);
        } catch (JsonProcessingException cause) {
            throw new IllegalStateException("Could not write " + payload + " as JSON", cause);
        }
    }
}
