package com.example.accessingdatarest.rest;

import java.util.List;
import java.util.stream.Collectors;

import com.fasterxml.jackson.databind.node.JsonNodeFactory;
import com.fasterxml.jackson.databind.node.ObjectNode;

/**
 * A hypermedia link, rendered either into a HAL document or into a {@code Link} header.
 */
public record Link(String rel, String href, boolean templated) {

	public static Link of(String rel, String href) {
		return new Link(rel, href, false);
	}

	public static Link templated(String rel, String href) {
		return new Link(rel, href, true);
	}

	public static String header(List<Link> links) {
		return links.stream().map(Link::header).collect(Collectors.joining(","));
	}

	public String header() {
		return "<" + href + ">;rel=\"" + rel + "\"";
	}

	public ObjectNode json() {
		ObjectNode node = JsonNodeFactory.instance.objectNode();
		node.put("href", href);
		if (templated) {
			node.put("templated", true);
		}
		return node;
	}
}
