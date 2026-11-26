package com.example.accessingdatarest.rest;

import java.io.IOException;
import java.util.List;
import java.util.Objects;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.node.ObjectNode;

import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;

import com.example.accessingdatarest.Person;

/**
 * Turns the payload of a write request into a person.
 *
 * <p>
 * A payload is read as a whole by a creation or a replacement, and merged into the stored entity by
 * a partial update, either field by field or by following a list of patch operations.
 */
public final class PersonPayloads {

	private static final String PERSON = Person.class.toString();

	private static final String NO_CONVERTER = "No suitable HttpMessageConverter found to read request body "
			+ "into object of type " + PERSON + " from request with content type of ";

	private static final String UNREADABLE = "Could not read an object of type " + PERSON + " from the request";

	private static final String UNREADABLE_PATCH = "Could not read payload";

	private static final String UNREADABLE_OPERATIONS = "Could not read PATCH operations; Expected "
			+ MediaTypes.JSON_PATCH_JSON;

	private PersonPayloads() {
	}

	/** Reads a payload describing a brand new person. */
	public static Person create(byte[] payload, MediaType contentType) {
		requireJson(contentType);
		Person person;
		try {
			person = Documents.mapper().readValue(payload, Person.class);
		}
		catch (JsonProcessingException ex) {
			throw refused("JSON parse error: " + ex.getOriginalMessage(), ex);
		}
		catch (IOException ex) {
			throw refused(UNREADABLE, ex);
		}
		if (person == null) {
			throw refused(UNREADABLE, (String) null);
		}
		return person;
	}

	/** Overwrites every property of a person with the ones held by the payload. */
	public static void replace(Person person, byte[] payload, MediaType contentType) {
		requireJson(contentType);
		ObjectNode properties = object(payload, UNREADABLE);
		try {
			Person read = Documents.mapper().treeToValue(properties, Person.class);
			person.setFirstName(read.getFirstName());
			person.setLastName(read.getLastName());
		}
		catch (JsonProcessingException ex) {
			throw refused(UNREADABLE, ex);
		}
	}

	/** Merges the properties held by the payload into a person. */
	public static void merge(Person person, byte[] payload, MediaType contentType) {
		requireJson(contentType);
		ObjectNode properties = object(payload, UNREADABLE_PATCH);
		try {
			Documents.mapper().readerForUpdating(person).readValue(properties);
		}
		catch (IOException ex) {
			throw refused(UNREADABLE_PATCH, ex);
		}
	}

	/** Applies a list of patch operations to a person. */
	public static void patch(Person person, byte[] payload) {
		JsonNode operations = read(payload, UNREADABLE_OPERATIONS);
		if (!operations.isArray()) {
			throw refused(UNREADABLE_OPERATIONS, "JsonNode must be an instance of ArrayNode");
		}
		for (JsonNode operation : operations) {
			PatchOperation.of(operation).apply(person);
		}
	}

	private static void requireJson(MediaType contentType) {
		if (contentType != null && !MediaTypes.isJson(contentType)) {
			throw refused(NO_CONVERTER + withCharset(contentType), (String) null);
		}
	}

	/** The reading side reports the charset it read the payload with, stated or not. */
	private static String withCharset(MediaType contentType) {
		return contentType.getParameters().containsKey(MediaType.CHARSET_PARAMETER) ? contentType.toString()
				: contentType + ";charset=UTF-8";
	}

	private static ObjectNode object(byte[] payload, String message) {
		try {
			return (ObjectNode) read(payload, message);
		}
		catch (ClassCastException ex) {
			throw refused(message, ex.getMessage());
		}
	}

	private static JsonNode read(byte[] payload, String message) {
		try {
			return Documents.mapper().readTree(payload);
		}
		catch (IOException ex) {
			throw refused(message, ex);
		}
	}

	static RuntimeException refused(String message, Throwable cause) {
		return refused(message, cause.getMessage());
	}

	static RuntimeException refused(String message, String causeMessage) {
		return Failures.refusedPayload(Response.Status.BAD_REQUEST, message, causeMessage);
	}

	/**
	 * A single patch operation, naming the property it works on and the value it writes.
	 */
	private record PatchOperation(String operation, String property, String from, JsonNode value) {

		private static final List<String> KNOWN = List.of("add", "remove", "replace", "move", "copy", "test");

		static PatchOperation of(JsonNode node) {
			String operation = node.path("op").asText();
			if (!KNOWN.contains(operation)) {
				throw refused(UNREADABLE_OPERATIONS, "Unrecognized operation type: " + operation);
			}
			return new PatchOperation(operation, property(node.path("path").asText()),
					node.has("from") ? property(node.path("from").asText()) : null, node.get("value"));
		}

		private static String property(String pointer) {
			String property = pointer.startsWith("/") ? pointer.substring(1) : pointer;
			if (!Representations.PERSON_PROPERTIES.contains(property)) {
				throw refused(UNREADABLE, "Couldn't find writable property for pointer segment " + property + " on "
						+ PERSON + " in " + pointer);
			}
			return property;
		}

		void apply(Person person) {
			switch (operation) {
				case "remove" -> write(person, property, null);
				case "add", "replace" -> write(person, property, text(value));
				case "move" -> {
					String moved = read(person, from);
					write(person, from, null);
					write(person, property, moved);
				}
				case "copy" -> write(person, property, read(person, from));
				case "test" -> {
					if (!Objects.equals(read(person, property), text(value))) {
						throw refused(UNREADABLE, "Test against path '/" + property + "' failed");
					}
				}
				default -> throw new IllegalStateException(operation);
			}
		}

		private static String text(JsonNode value) {
			return value == null || value.isNull() ? null : value.asText();
		}

		private static String read(Person person, String property) {
			return "firstName".equals(property) ? person.getFirstName() : person.getLastName();
		}

		private static void write(Person person, String property, String value) {
			if ("firstName".equals(property)) {
				person.setFirstName(value);
			}
			else {
				person.setLastName(value);
			}
		}
	}
}
