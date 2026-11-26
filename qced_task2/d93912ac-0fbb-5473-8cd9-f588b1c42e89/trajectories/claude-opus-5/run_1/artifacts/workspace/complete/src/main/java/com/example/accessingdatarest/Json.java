package com.example.accessingdatarest;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.core.StreamReadFeature;
import com.fasterxml.jackson.databind.DeserializationFeature;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.ObjectWriter;
import com.fasterxml.jackson.databind.json.JsonMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;

/**
 * The JSON reader and writers shared by the resources: representations are indented, the compact
 * writer renders the error payloads, and parse errors never quote the payload back.
 */
public final class Json {

	private static final ObjectMapper MAPPER = JsonMapper.builder()
			.disable(StreamReadFeature.INCLUDE_SOURCE_IN_LOCATION)
			.disable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
			.build();

	private static final ObjectWriter INDENTED = MAPPER.writerWithDefaultPrettyPrinter();

	private Json() {
	}

	public static ObjectMapper mapper() {
		return MAPPER;
	}

	public static ObjectNode object() {
		return MAPPER.createObjectNode();
	}

	/**
	 * An indented representation, as hypermedia documents are rendered. Written as the bytes that
	 * go on the wire, so that a character outside the basic plane is escaped rather than encoded.
	 */
	public static byte[] indented(JsonNode node) {
		try {
			return INDENTED.writeValueAsBytes(node);
		}
		catch (JsonProcessingException ex) {
			throw new IllegalStateException(ex);
		}
	}

	/** A compact document, as the error payloads are rendered. */
	public static String compact(JsonNode node) {
		return node.toString();
	}
}
