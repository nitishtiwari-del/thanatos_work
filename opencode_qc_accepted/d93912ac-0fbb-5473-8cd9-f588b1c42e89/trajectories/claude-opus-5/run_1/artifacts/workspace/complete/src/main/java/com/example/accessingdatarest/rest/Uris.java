package com.example.accessingdatarest.rest;

import jakarta.ws.rs.core.UriInfo;

/**
 * Builds the absolute URIs of the exported resources from the URI the request was sent to.
 */
public final class Uris {

	private final String base;

	private Uris(String base) {
		this.base = base;
	}

	public static Uris of(UriInfo uriInfo) {
		String base = uriInfo.getBaseUri().toString();
		return new Uris(base.endsWith("/") ? base.substring(0, base.length() - 1) : base);
	}

	public String root() {
		return base + "/";
	}

	public String people() {
		return base + "/people";
	}

	public String person(long id) {
		return base + "/people/" + id;
	}

	public String search() {
		return people() + "/search";
	}

	public String searchMethod(String name) {
		return search() + "/" + name;
	}

	public String profile() {
		return base + "/profile";
	}

	public String peopleProfile() {
		return profile() + "/people";
	}
}
