package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.JsonNode;

import java.util.List;
import java.util.Objects;
import java.util.Set;

/**
 * Applies a sequence of JSON patch operations to a person.
 */
public final class JsonPatch {

	private static final Set<String> OPERATIONS = Set.of("add", "replace", "remove", "copy", "move",
			"test");

	private JsonPatch() {
	}

	public static Person applyTo(Person person, JsonNode patch) {
		if (patch == null || !patch.isArray()) {
			throw unreadable("JsonNode must be an instance of ArrayNode");
		}
		for (JsonNode operation : patch) {
			apply(person, operation);
		}
		return person;
	}

	private static void apply(Person person, JsonNode operation) {
		String name = operation.path("op").asText();
		if (!OPERATIONS.contains(name)) {
			throw unreadable("Unrecognized operation type: " + name);
		}
		String property = property(operation.path("path").asText());
		switch (name) {
			case "add", "replace" ->
				PersonProperties.write(person, property, operation.path("value").asText(null));
			case "remove" -> PersonProperties.write(person, property, null);
			case "copy" -> PersonProperties.write(person, property,
					PersonProperties.read(person, property(operation.path("from").asText())));
			case "move" -> move(person, property(operation.path("from").asText()), property);
			default -> test(person, property, operation.path("value").asText(null));
		}
	}

	private static void move(Person person, String from, String to) {
		PersonProperties.write(person, to, PersonProperties.read(person, from));
		PersonProperties.write(person, from, null);
	}

	private static void test(Person person, String property, String expected) {
		if (!Objects.equals(PersonProperties.read(person, property), expected)) {
			throw rejected("Test against path '/" + property + "' failed");
		}
	}

	/** A pointer naming anything but a property that can be written is not a pointer at all. */
	private static String property(String pointer) {
		String property = pointer.startsWith("/") ? pointer.substring(1) : pointer;
		if (!PersonProperties.isWritable(property)) {
			throw rejected("Couldn't find writable property for pointer segment " + property + " on "
					+ PersonPayloads.TARGET + " in " + pointer);
		}
		return property;
	}

	/** A patch document that cannot be read as a sequence of operations at all. */
	private static RepositoryFailureException unreadable(String cause) {
		return new RepositoryFailureException(400,
				"Could not read PATCH operations; Expected " + RepresentationType.JSON_PATCH,
				List.of(cause));
	}

	/** A patch that reads as operations, but not operations on a person. */
	private static RepositoryFailureException rejected(String cause) {
		return new RepositoryFailureException(400, PersonPayloads.UNREADABLE, List.of(cause));
	}
}
