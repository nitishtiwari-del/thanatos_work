package com.example.accessingdatarest.rest;

import java.util.ArrayList;
import java.util.List;

import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.JsonNodeFactory;
import com.fasterxml.jackson.databind.node.ObjectNode;

import com.example.accessingdatarest.Person;

/**
 * Builds the documents served by the repository endpoints.
 */
public final class Representations {

	/** The properties of a person that are part of its representation. */
	public static final List<String> PERSON_PROPERTIES = List.of("firstName", "lastName");

	private static final String COLLECTION_REL = "people";

	private static final String ITEM_REL = "person";

	private Representations() {
	}

	public static Representation root(Uris uris) {
		return Representation.document().links(List.of(
				Link.templated(COLLECTION_REL, uris.people() + "{?page,size,sort*}"),
				Link.of("profile", uris.profile())));
	}

	public static Representation person(Person person, Uris uris) {
		return Representation.document()
				.property("firstName", person.getFirstName())
				.property("lastName", person.getLastName())
				.links(personLinks(person, uris));
	}

	public static List<Link> personLinks(Person person, Uris uris) {
		String self = uris.person(person.getId());
		return List.of(Link.of("self", self), Link.of(ITEM_REL, self));
	}

	public static List<Link> collectionLinks(String self, Uris uris) {
		return List.of(Link.of("self", self), Link.of("profile", uris.peopleProfile()),
				Link.of("search", uris.search()));
	}

	public static Representation page(List<Person> content, long totalElements, PageParameters parameters,
			Uris uris) {
		int totalPages = parameters.size() == 0 ? 0 : (int) Math.ceil((double) totalElements / parameters.size());
		int number = parameters.number();
		boolean hasPrevious = number > 0;
		boolean hasNext = number + 1 < totalPages;

		List<Link> links = new ArrayList<>();
		if (hasPrevious || hasNext) {
			links.add(pageLink("first", 0, parameters, uris));
		}
		if (hasPrevious) {
			links.add(pageLink("prev", number - 1, parameters, uris));
		}
		links.add(pageLink("self", number, parameters, uris));
		if (hasNext) {
			links.add(pageLink("next", number + 1, parameters, uris));
		}
		if (hasPrevious || hasNext) {
			links.add(pageLink("last", totalPages - 1, parameters, uris));
		}
		links.add(Link.of("profile", uris.peopleProfile()));
		links.add(Link.of("search", uris.search()));

		return Representation.document()
				.embedded(COLLECTION_REL, content.stream().map(person -> person(person, uris)).toList())
				.links(links)
				.page(parameters.size(), totalElements, totalPages, number);
	}

	private static Link pageLink(String rel, int pageNumber, PageParameters parameters, Uris uris) {
		return Link.of(rel, uris.people() + "?" + parameters.query(pageNumber));
	}

	public static Representation searchIndex(String self, Uris uris) {
		return Representation.document().links(List.of(
				Link.templated("findByLastName", uris.searchMethod("findByLastName") + "{?name}"),
				Link.of("self", self)));
	}

	public static Representation queryResult(List<Person> people, String self, Uris uris) {
		return Representation.document()
				.embedded(COLLECTION_REL, people.stream().map(person -> person(person, uris)).toList())
				.links(List.of(Link.of("self", self)));
	}

	public static Representation profile(Uris uris) {
		return Representation.document().links(List.of(
				Link.of("self", uris.profile()),
				Link.of(COLLECTION_REL, uris.peopleProfile())));
	}

	/** The profile index as rendered outside of HAL: a plain array of links. */
	public static ObjectNode profileLinks(Uris uris) {
		ObjectNode document = JsonNodeFactory.instance.objectNode();
		ArrayNode links = document.putArray("links");
		for (Link link : List.of(Link.of("self", uris.profile()), Link.of(COLLECTION_REL, uris.peopleProfile()))) {
			ObjectNode node = links.addObject();
			node.put("rel", link.rel());
			node.put("href", link.href());
		}
		return document;
	}

	/** The profile of the person resources, as an application-level profile semantics document. */
	public static ObjectNode alps(Uris uris) {
		ArrayNode descriptors = JsonNodeFactory.instance.arrayNode();

		ObjectNode representation = descriptors.addObject();
		representation.put("id", "person-representation");
		representation.put("href", uris.peopleProfile());
		ArrayNode properties = representation.putArray("descriptor");
		for (String property : PERSON_PROPERTIES) {
			semantic(properties.addObject(), property);
		}

		descriptor(descriptors, "create-people", COLLECTION_REL, "UNSAFE");
		ObjectNode get = descriptor(descriptors, "get-people", COLLECTION_REL, "SAFE");
		ArrayNode parameters = (ArrayNode) get.get("descriptor");
		documented(parameters.addObject(), "page", "The page to return.");
		documented(parameters.addObject(), "size", "The size of the page to return.");
		documented(parameters.addObject(), "sort", "The sorting criteria to use to calculate the content of the page.");
		descriptor(descriptors, "delete-person", ITEM_REL, "IDEMPOTENT");
		descriptor(descriptors, "get-person", ITEM_REL, "SAFE");
		descriptor(descriptors, "update-person", ITEM_REL, "IDEMPOTENT");
		descriptor(descriptors, "patch-person", ITEM_REL, "UNSAFE");

		ObjectNode query = descriptors.addObject();
		query.put("name", "findByLastName");
		query.put("type", "SAFE");
		semantic(query.putArray("descriptor").addObject(), "name");

		ObjectNode document = JsonNodeFactory.instance.objectNode();
		ObjectNode alps = document.putObject("alps");
		alps.put("version", "1.0");
		alps.set("descriptor", descriptors);
		return document;
	}

	/** The profile of the person resources, as a JSON schema. */
	public static ObjectNode schema() {
		ObjectNode document = JsonNodeFactory.instance.objectNode();
		document.put("title", "Person");
		document.putObject("definitions");
		ObjectNode properties = document.putObject("properties");
		property(properties.putObject("firstName"), "First name");
		property(properties.putObject("lastName"), "Last name");
		document.put("type", "object");
		document.put("$schema", "http://json-schema.org/draft-04/schema#");
		return document;
	}

	private static ObjectNode descriptor(ArrayNode descriptors, String id, String name, String type) {
		ObjectNode descriptor = descriptors.addObject();
		descriptor.put("id", id);
		descriptor.put("name", name);
		descriptor.put("type", type);
		descriptor.putArray("descriptor");
		descriptor.put("rt", "#person-representation");
		return descriptor;
	}

	private static void semantic(ObjectNode descriptor, String name) {
		descriptor.put("name", name);
		descriptor.put("type", "SEMANTIC");
	}

	private static void documented(ObjectNode descriptor, String name, String documentation) {
		semantic(descriptor, name);
		ObjectNode doc = descriptor.putObject("doc");
		doc.put("format", "TEXT");
		doc.put("value", documentation);
	}

	private static void property(ObjectNode property, String title) {
		property.put("title", title);
		property.put("readOnly", false);
		property.put("type", "string");
	}
}
