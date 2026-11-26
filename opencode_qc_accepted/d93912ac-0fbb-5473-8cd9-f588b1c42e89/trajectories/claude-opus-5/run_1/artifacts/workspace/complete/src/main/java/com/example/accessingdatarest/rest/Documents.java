package com.example.accessingdatarest.rest;

import java.nio.charset.StandardCharsets;

import com.fasterxml.jackson.annotation.JsonIgnoreProperties;
import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.core.StreamReadFeature;
import com.fasterxml.jackson.databind.DeserializationFeature;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.ObjectWriter;
import com.fasterxml.jackson.databind.json.JsonMapper;

import jakarta.ws.rs.core.MediaType;

import com.example.accessingdatarest.Person;

/**
 * The JSON mapper used for payloads and documents, and the rendering of the documents.
 */
public final class Documents {

	private static final ObjectMapper MAPPER = JsonMapper.builder()
			.disable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
			.disable(StreamReadFeature.INCLUDE_SOURCE_IN_LOCATION)
			.addMixIn(Person.class, StoredProperties.class)
			.build();

	private static final ObjectWriter PRETTY = MAPPER.writerWithDefaultPrettyPrinter();

	/** The identifier of an entry is handed out by the store, never read from a payload. */
	@JsonIgnoreProperties("id")
	private abstract static class StoredProperties {
	}

	private Documents() {
	}

	public static ObjectMapper mapper() {
		return MAPPER;
	}

	public static byte[] render(Representation representation, MediaType type) {
		if (MediaTypes.URI_LIST_TYPE.isCompatible(type)) {
			StringBuilder uris = new StringBuilder();
			representation.uris().forEach(uri -> uris.append(uri).append('\n'));
			return uris.toString().getBytes(StandardCharsets.UTF_8);
		}
		return render(representation.json());
	}

	public static byte[] render(JsonNode document) {
		return write(PRETTY, document);
	}

	public static byte[] renderCompact(JsonNode document) {
		return write(MAPPER.writer(), document);
	}

	private static byte[] write(ObjectWriter writer, JsonNode document) {
		try {
			return writer.writeValueAsBytes(document);
		}
		catch (JsonProcessingException ex) {
			throw new IllegalStateException("Could not render " + document, ex);
		}
	}
}
