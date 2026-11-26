package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;

import java.util.ArrayList;
import java.util.List;

/**
 * Renders people, pages of people and the resources pointing at them as hypermedia documents.
 */
public final class PersonRepresentations {

	private final String base;

	public PersonRepresentations(String base) {
		this.base = base;
	}

	public String collectionHref() {
		return base + "/people";
	}

	public String itemHref(Object id) {
		return base + "/people/" + id;
	}

	public String searchHref() {
		return base + "/people/search";
	}

	public String profileHref() {
		return base + "/profile/people";
	}

	public Hal itemLinks(Person person) {
		String href = itemHref(person.getId());
		return new Hal().link("self", href).link("person", href);
	}

	/** The links of the collection resource itself, without the page it is being read through. */
	public Hal collectionLinks() {
		return new Hal().link("self", collectionHref())
				.link("profile", profileHref())
				.link("search", searchHref());
	}

	public ObjectNode item(Person person) {
		ObjectNode node = Json.object();
		node.put("firstName", person.getFirstName());
		node.put("lastName", person.getLastName());
		node.set("_links", itemLinks(person).asLinksObject());
		return node;
	}

	public ObjectNode page(List<Person> people, PageParameters parameters, long totalElements) {
		ObjectNode node = Json.object();
		node.set("_embedded", embedded(people));
		node.set("_links", pageLinks(parameters, totalElements).asLinksObject());
		ObjectNode page = node.putObject("page");
		page.put("size", parameters.size());
		page.put("totalElements", totalElements);
		page.put("totalPages", parameters.totalPages(totalElements));
		page.put("number", parameters.number());
		return node;
	}

	/**
	 * A page that can be navigated away from also points at the first and the last page, and at
	 * whichever of its neighbours exists.
	 */
	public Hal pageLinks(PageParameters parameters, long totalElements) {
		int totalPages = parameters.totalPages(totalElements);
		boolean hasPrevious = parameters.number() > 0;
		boolean hasNext = parameters.number() + 1 < totalPages;
		Hal links = new Hal();
		if (hasPrevious || hasNext) {
			links.link("first", pageHref(parameters, 0));
		}
		if (hasPrevious) {
			links.link("prev", pageHref(parameters, parameters.number() - 1));
		}
		links.link("self", pageHref(parameters, parameters.number()));
		if (hasNext) {
			links.link("next", pageHref(parameters, parameters.number() + 1));
		}
		if (hasPrevious || hasNext) {
			links.link("last", pageHref(parameters, totalPages - 1));
		}
		return links.link("profile", profileHref()).link("search", searchHref());
	}

	/** The result of a query method: the matches and the query that found them. */
	public ObjectNode queryResult(List<Person> people, String selfHref) {
		ObjectNode node = Json.object();
		node.set("_embedded", embedded(people));
		node.set("_links", new Hal().link("self", selfHref).asLinksObject());
		return node;
	}

	/** The queries the repository answers, the index pointing back at itself as it was asked for. */
	public ObjectNode searchIndex(String selfHref) {
		ObjectNode node = Json.object();
		node.set("_links", new Hal()
				.template("findByLastName", base + "/people/search/findByLastName{?name}")
				.link("self", selfHref)
				.asLinksObject());
		return node;
	}

	/** The page rendered as the list of URIs it, its neighbours and its content live at. */
	public String uriList(List<Person> people, PageParameters parameters, long totalElements) {
		List<String> uris = new ArrayList<>(pageLinks(parameters, totalElements).hrefs());
		people.forEach(person -> uris.add(itemHref(person.getId())));
		return String.join("\n", uris);
	}

	private String pageHref(PageParameters parameters, int pageNumber) {
		return collectionHref() + '?' + parameters.query(pageNumber);
	}

	private ObjectNode embedded(List<Person> people) {
		ObjectNode embedded = Json.object();
		ArrayNode array = embedded.putArray("people");
		people.forEach(person -> array.add(item(person)));
		return embedded;
	}
}
