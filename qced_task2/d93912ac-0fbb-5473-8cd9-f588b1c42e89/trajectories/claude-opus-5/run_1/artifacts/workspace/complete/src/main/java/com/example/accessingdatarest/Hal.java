package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;

import java.util.Collection;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;
import java.util.StringJoiner;

/**
 * An ordered set of links, renderable both as the {@code _links} object of a HAL document and as
 * the {@code Link} header or {@code text/uri-list} body that carry the same information.
 */
public final class Hal {

	private final Map<String, String> links = new LinkedHashMap<>();

	private final Set<String> templated = new HashSet<>();

	public Hal link(String relation, String href) {
		links.put(relation, href);
		return this;
	}

	/** Adds a link whose href is a URI template rather than a URI. */
	public Hal template(String relation, String href) {
		links.put(relation, href);
		templated.add(relation);
		return this;
	}

	public ObjectNode asLinksObject() {
		ObjectNode node = Json.object();
		links.forEach((relation, href) -> {
			ObjectNode link = node.putObject(relation);
			link.put("href", href);
			if (templated.contains(relation)) {
				link.put("templated", true);
			}
		});
		return node;
	}

	/** The links as an array of relation and href pairs, the plain hypermedia rendering. */
	public ArrayNode asLinksArray() {
		ArrayNode array = Json.mapper().createArrayNode();
		links.forEach((relation, href) -> {
			ObjectNode link = array.addObject();
			link.put("rel", relation);
			link.put("href", href);
		});
		return array;
	}

	/** The addresses these links point at, in the order the links were added. */
	public Collection<String> hrefs() {
		return links.values();
	}

	public String asLinkHeader() {
		StringJoiner joiner = new StringJoiner(",");
		links.forEach((relation, href) -> joiner.add("<" + href + ">;rel=\"" + relation + "\""));
		return joiner.toString();
	}
}
