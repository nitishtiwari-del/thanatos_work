package com.example.accessingdatarest.rest;

import java.util.List;

import com.fasterxml.jackson.databind.node.JsonNodeFactory;
import com.fasterxml.jackson.databind.node.ObjectNode;

import jakarta.ws.rs.WebApplicationException;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;

/**
 * The answers given when a request cannot be carried out.
 */
public final class Failures {

	private Failures() {
	}

	/** A resource that is not there: answered without a body. */
	public static WebApplicationException notFound() {
		return new WebApplicationException(Response.status(Response.Status.NOT_FOUND).build());
	}

	/** A request for a format that is not served. */
	public static WebApplicationException notAcceptable(MediaType supported, List<MediaType> acceptable,
			String path) {
		Response.ResponseBuilder response = Response.status(Response.Status.NOT_ACCEPTABLE)
				.header(HttpHeaders.ACCEPT, supported);
		return new WebApplicationException(report(response,
				ErrorDocuments.render(Response.Status.NOT_ACCEPTABLE.getStatusCode(), "Not Acceptable", path,
						acceptable)));
	}

	/** A request that no endpoint answers. */
	public static WebApplicationException noEndpoint(String path, List<MediaType> acceptable) {
		return failed(Response.Status.NOT_FOUND, "Not Found", path, acceptable);
	}

	/** A method an address does not serve, reported with the ones it does. */
	public static WebApplicationException notAllowed(String allowed, String path, List<MediaType> acceptable) {
		Response.Status status = Response.Status.METHOD_NOT_ALLOWED;
		return new WebApplicationException(report(Response.status(status).header(HttpHeaders.ALLOW, allowed),
				ErrorDocuments.render(status.getStatusCode(), status.getReasonPhrase(), path, acceptable)));
	}

	/**
	 * A write made conditional on a version of the entry: an entry carries none, so the condition
	 * can only fail, and the version it was asked to hold is handed back.
	 */
	public static WebApplicationException versionMismatch(String version) {
		return new WebApplicationException(Response.status(Response.Status.PRECONDITION_FAILED)
				.header(HttpHeaders.ETAG, version.startsWith("\"") ? version : "\"" + version + "\"")
				.build());
	}

	public static WebApplicationException failed(Response.Status status, String reason, String path,
			List<MediaType> acceptable) {
		return new WebApplicationException(report(Response.status(status),
				ErrorDocuments.render(status.getStatusCode(), reason, path, acceptable)));
	}

	/** A payload that could not be turned into an entity, reported with the reason it was refused. */
	public static WebApplicationException refusedPayload(Response.Status status, String message,
			String causeMessage) {
		ObjectNode document = JsonNodeFactory.instance.objectNode();
		if (causeMessage == null) {
			document.putNull("cause");
		}
		else {
			ObjectNode cause = document.putObject("cause");
			cause.putNull("cause");
			cause.put("message", causeMessage);
		}
		document.put("message", message);
		return new WebApplicationException(Response.status(status)
				.header(HttpHeaders.CONTENT_TYPE, MediaType.APPLICATION_JSON)
				.entity(Documents.renderCompact(document))
				.build());
	}

	private static Response report(Response.ResponseBuilder builder, ErrorDocuments.Rendering rendering) {
		if (rendering.type() == null) {
			return builder.build();
		}
		builder.header(HttpHeaders.CONTENT_TYPE, rendering.type());
		if (rendering.language() != null) {
			builder.header(HttpHeaders.CONTENT_LANGUAGE, rendering.language());
		}
		return builder.entity(rendering.body()).build();
	}
}
