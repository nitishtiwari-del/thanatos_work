package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;

import java.util.List;

/**
 * Renders the profile of the exported repository: its index, the application level profile
 * semantics of the person representation and its JSON schema.
 */
public final class ProfileRepresentations {

	private static final String SEMANTIC = "SEMANTIC";

	private static final List<String> PROPERTIES = List.of("firstName", "lastName");

	private final String base;

	public ProfileRepresentations(String base) {
		this.base = base;
	}

	public String selfHref() {
		return base + "/profile";
	}

	public String peopleHref() {
		return base + "/profile/people";
	}

	public Hal links() {
		return new Hal().link("self", selfHref()).link("people", peopleHref());
	}

	public ObjectNode index(boolean hypertext) {
		ObjectNode node = Json.object();
		if (hypertext) {
			node.set("_links", links().asLinksObject());
		}
		else {
			node.set("links", links().asLinksArray());
		}
		return node;
	}

	public ObjectNode applicationLevelProfile() {
		ObjectNode node = Json.object();
		ObjectNode alps = node.putObject("alps");
		alps.put("version", "1.0");
		ArrayNode descriptors = alps.putArray("descriptor");

		ObjectNode representation = descriptors.addObject();
		representation.put("id", "person-representation");
		representation.put("href", peopleHref());
		ArrayNode properties = representation.putArray("descriptor");
		for (String property : PROPERTIES) {
			ObjectNode descriptor = properties.addObject();
			descriptor.put("name", property);
			descriptor.put("type", SEMANTIC);
		}

		descriptors.add(operation("create-people", "people", "UNSAFE", false));
		descriptors.add(operation("get-people", "people", "SAFE", true));
		descriptors.add(operation("delete-person", "person", "IDEMPOTENT", false));
		descriptors.add(operation("get-person", "person", "SAFE", false));
		descriptors.add(operation("update-person", "person", "IDEMPOTENT", false));
		descriptors.add(operation("patch-person", "person", "UNSAFE", false));

		ObjectNode query = descriptors.addObject();
		query.put("name", "findByLastName");
		query.put("type", "SAFE");
		ObjectNode parameter = query.putArray("descriptor").addObject();
		parameter.put("name", "name");
		parameter.put("type", SEMANTIC);
		return node;
	}

	public ObjectNode jsonSchema() {
		ObjectNode node = Json.object();
		node.put("title", "Person");
		node.putObject("definitions");
		ObjectNode properties = node.putObject("properties");
		for (String property : PROPERTIES) {
			ObjectNode descriptor = properties.putObject(property);
			descriptor.put("title", title(property));
			descriptor.put("readOnly", false);
			descriptor.put("type", "string");
		}
		node.put("type", "object");
		node.put("$schema", "http://json-schema.org/draft-04/schema#");
		return node;
	}

	private ObjectNode operation(String id, String name, String type, boolean paged) {
		ObjectNode node = Json.object();
		node.put("id", id);
		node.put("name", name);
		node.put("type", type);
		ArrayNode descriptors = node.putArray("descriptor");
		if (paged) {
			descriptors.add(documented("page", "The page to return."));
			descriptors.add(documented("size", "The size of the page to return."));
			descriptors.add(documented("sort",
					"The sorting criteria to use to calculate the content of the page."));
		}
		node.put("rt", "#person-representation");
		return node;
	}

	private ObjectNode documented(String name, String documentation) {
		ObjectNode node = Json.object();
		node.put("name", name);
		node.put("type", SEMANTIC);
		ObjectNode doc = node.putObject("doc");
		doc.put("format", "TEXT");
		doc.put("value", documentation);
		return node;
	}

	/** {@code firstName} is documented as {@code First name}. */
	private static String title(String property) {
		StringBuilder title = new StringBuilder();
		for (char character : property.toCharArray()) {
			if (Character.isUpperCase(character)) {
				title.append(' ').append(Character.toLowerCase(character));
			}
			else {
				title.append(character);
			}
		}
		title.setCharAt(0, Character.toUpperCase(title.charAt(0)));
		return title.toString();
	}
}
