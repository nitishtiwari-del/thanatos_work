package com.example.accessingdatarest;

import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.Response;

import java.util.List;

/**
 * The body a failure report is written with, chosen from what the client said it would accept: a
 * page for a browser, a document for anything that reads JSON, and nothing at all for a client
 * that reads neither.
 */
public record ErrorPayload(String contentType, String contentLanguage, String body) {

	private static final ErrorPayload NONE = new ErrorPayload(null, null, null);

	private static ErrorPayload of(int status, String path, String accept) {
		List<RepresentationType> requested = requested(accept);
		if (requested.stream().anyMatch(RepresentationType::isHtmlCompatible)) {
			return new ErrorPayload("text/html;charset=UTF-8", "en-US",
					ErrorRepresentations.page(status));
		}
		String report = ErrorRepresentations.report(status, path);
		if (requested.isEmpty()) {
			return new ErrorPayload(RepresentationType.JSON, null, report);
		}
		for (RepresentationType type : requested) {
			if (type.isWildcard()) {
				return new ErrorPayload(RepresentationType.JSON, null, report);
			}
			if (type.isJsonCompatible() && type.isWritable()) {
				return new ErrorPayload(type.value(), null, report);
			}
		}
		return NONE;
	}

	/** The answer to a request that failed, carrying whichever report the client can read. */
	public static Response.ResponseBuilder reported(int status, String path, String accept) {
		ErrorPayload payload = of(status, path, accept);
		Response.ResponseBuilder builder = Response.status(status);
		if (payload.body == null) {
			return builder;
		}
		builder.header(HttpHeaders.CONTENT_TYPE, payload.contentType).entity(payload.body);
		if (payload.contentLanguage != null) {
			builder.header("Content-Language", payload.contentLanguage);
		}
		return builder;
	}

	private static List<RepresentationType> requested(String accept) {
		try {
			return RepresentationType.parseAll(accept);
		}
		catch (UnparseableRepresentationTypeException ex) {
			return List.of();
		}
	}
}
