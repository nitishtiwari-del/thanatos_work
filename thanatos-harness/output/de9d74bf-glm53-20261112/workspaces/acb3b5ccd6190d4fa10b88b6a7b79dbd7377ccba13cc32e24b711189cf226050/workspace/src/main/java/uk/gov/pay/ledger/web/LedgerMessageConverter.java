package uk.gov.pay.ledger.web;

import com.fasterxml.jackson.core.JsonParser;
import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.http.HttpInputMessage;
import org.springframework.http.HttpOutputMessage;
import org.springframework.http.MediaType;
import org.springframework.http.converter.GenericHttpMessageConverter;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.web.context.request.RequestContextHolder;
import org.springframework.web.context.request.ServletRequestAttributes;
import org.springframework.util.StreamUtils;

import java.io.IOException;
import java.io.OutputStream;
import java.lang.reflect.Type;
import java.util.List;

/**
 * Reads and writes the request and response entities the way the original service's JAX-RS
 * runtime does: JSON entities are read with the shared object mapper and an empty entity reads as
 * no value, a streaming output writes itself, and anything else is written as JSON. The content
 * type of a response was negotiated and set while routing.
 */
public class LedgerMessageConverter implements GenericHttpMessageConverter<Object> {

    private final ObjectMapper objectMapper;

    public LedgerMessageConverter(ObjectMapper objectMapper) {
        this.objectMapper = objectMapper;
    }

    @Override
    public boolean canRead(Class<?> clazz, MediaType mediaType) {
        return mediaType == null || isJson(mediaType);
    }

    @Override
    public boolean canRead(Type type, Class<?> contextClass, MediaType mediaType) {
        return canRead(null, mediaType);
    }

    @Override
    public boolean canWrite(Class<?> clazz, MediaType mediaType) {
        return true;
    }

    @Override
    public boolean canWrite(Type type, Class<?> clazz, MediaType mediaType) {
        return true;
    }

    @Override
    public List<MediaType> getSupportedMediaTypes() {
        return List.of(MediaType.ALL);
    }

    @Override
    public Object read(Class<?> clazz, HttpInputMessage inputMessage) throws IOException {
        return read(clazz, null, inputMessage);
    }

    @Override
    public Object read(Type type, Class<?> contextClass, HttpInputMessage inputMessage) throws IOException {
        byte[] body = StreamUtils.copyToByteArray(inputMessage.getBody());
        if (body.length == 0) {
            return null;
        }
        try (JsonParser parser = objectMapper.getFactory().createParser(body)) {
            if (parser.nextToken() == null) {
                return null;
            }
            return objectMapper.readValue(parser,
                    objectMapper.constructType(type == null ? Object.class : type));
        } catch (JsonProcessingException e) {
            throw new HttpMessageNotReadableException("Unable to process JSON", e, inputMessage);
        }
    }

    @Override
    public void write(Object entity, MediaType contentType, HttpOutputMessage outputMessage) throws IOException {
        negotiatedContentType();
        if (entity instanceof StreamingOutput streamingOutput) {
            try (OutputStream body = outputMessage.getBody()) {
                streamingOutput.write(body);
            }
            return;
        }
        byte[] body = objectMapper.writeValueAsBytes(entity);
        StreamUtils.copy(body, outputMessage.getBody());
    }

    /**
     * The content type negotiated while routing, set on the response as the original service's
     * runtime sets it when an entity is written. An answer whose content type is already set,
     * like one of the service's error answers, keeps its own content type, and an answer without
     * an entity carries none.
     */
    private static void negotiatedContentType() {
        if (RequestContextHolder.getRequestAttributes() instanceof ServletRequestAttributes attributes) {
            Object negotiated = attributes.getRequest().getAttribute(
                    LedgerRequestMappingHandlerMapping.NEGOTIATED_MEDIA_TYPE_ATTRIBUTE);
            if (negotiated instanceof MediaTypeValue mediaTypeValue
                    && attributes.getResponse().getContentType() == null) {
                attributes.getResponse().setContentType(mediaTypeValue.toContentType());
            }
        }
    }

    @Override
    public void write(Object entity, Type type, MediaType contentType, HttpOutputMessage outputMessage)
            throws IOException {
        write(entity, contentType, outputMessage);
    }

    /**
     * The media types the original service's JSON reader accepts.
     */
    private static boolean isJson(MediaType mediaType) {
        String subtype = mediaType.getSubtype();
        return mediaType.getType().equalsIgnoreCase("application")
                && (subtype.equalsIgnoreCase("json") || subtype.equalsIgnoreCase("x-json")
                || subtype.equalsIgnoreCase("javascript") || subtype.equalsIgnoreCase("x-javascript")
                || subtype.endsWith("+json"));
    }
}
