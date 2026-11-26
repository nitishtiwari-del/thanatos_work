package com.example.accessingdatarest.rest;

import java.util.ArrayList;
import java.util.List;
import java.util.stream.Stream;

import com.fasterxml.jackson.databind.node.JsonNodeFactory;
import com.fasterxml.jackson.databind.node.ObjectNode;

/**
 * A hypermedia document, rendered either as JSON or as the list of the URIs it holds.
 */
public final class Representation {

	private final ObjectNode json = JsonNodeFactory.instance.objectNode();

	private final List<String> linkUris = new ArrayList<>();

	private final List<String> embeddedUris = new ArrayList<>();

	public static Representation document() {
		return new Representation();
	}

	public Representation property(String name, String value) {
		json.put(name, value);
		return this;
	}

	public Representation links(List<Link> links) {
		ObjectNode node = json.putObject("_links");
		for (Link link : links) {
			node.set(link.rel(), link.json());
			if (!link.templated()) {
				linkUris.add(link.href());
			}
		}
		return this;
	}

	public Representation embedded(String rel, List<Representation> resources) {
		json.putObject("_embedded").putArray(rel)
				.addAll(resources.stream().map(Representation::json).toList());
		resources.forEach(resource -> embeddedUris.add(resource.uris().get(0)));
		return this;
	}

	public Representation page(int size, long totalElements, int totalPages, int number) {
		ObjectNode node = json.putObject("page");
		node.put("size", size);
		node.put("totalElements", totalElements);
		node.put("totalPages", totalPages);
		node.put("number", number);
		return this;
	}

	public ObjectNode json() {
		return json;
	}

	public List<String> uris() {
		return Stream.concat(linkUris.stream(), embeddedUris.stream()).toList();
	}
}
