package com.example.accessingdatarest.rest;

import java.util.List;

import com.fasterxml.jackson.databind.JsonNode;

import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;

/**
 * The shapes of the answers given by the repository endpoints.
 */
public final class Responses {

	private static final String ACCEPT_PATCH = "Accept-Patch";

	private Responses() {
	}

	public static Response document(Representation representation, Response.Status status, MediaType type) {
		return body(representation, type).status(status).build();
	}

	/** Renders a document, leaving a list of URIs without a content type, as the writer of that format does. */
	public static Response.ResponseBuilder body(Representation representation, MediaType type) {
		return rendered(Documents.render(representation, type), type);
	}

	public static Response.ResponseBuilder body(JsonNode document, MediaType type) {
		return rendered(Documents.render(document), type);
	}

	/** Answers with the headers of a document alone. */
	public static Response empty(MediaType type) {
		return Response.ok().header(HttpHeaders.CONTENT_TYPE, type.toString()).build();
	}

	/** Answers a request for the headers alone, which carries the links of the document in a header. */
	public static Response head(List<Link> links) {
		Response.ResponseBuilder response = Response.noContent();
		if (!links.isEmpty()) {
			response.header(HttpHeaders.LINK, Link.header(links));
		}
		return response.build();
	}

	public static Response options(String methods, List<String> patchFormats) {
		Response.ResponseBuilder response = Response.ok().header(HttpHeaders.ALLOW, methods);
		patchFormats.forEach(format -> response.header(ACCEPT_PATCH, format));
		return response.build();
	}

	private static Response.ResponseBuilder rendered(byte[] body, MediaType type) {
		return Response.ok().entity(body).header(HttpHeaders.CONTENT_TYPE, type.toString());
	}
}
