package com.example.accessingdatarest.rest;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.UriInfo;

/**
 * Picks the format of an answer from the formats the client accepts.
 */
public final class Negotiation {

	private Negotiation() {
	}

	/**
	 * Returns the first served format the client accepts, most wanted first.
	 * @throws jakarta.ws.rs.WebApplicationException if the client accepts none of them
	 */
	public static MediaType best(HttpHeaders headers, List<MediaType> served, UriInfo uriInfo) {
		for (MediaType accepted : headers.getAcceptableMediaTypes()) {
			for (MediaType candidate : served) {
				if (accepted.isCompatible(candidate)) {
					return named(accepted) ? stated(accepted) : candidate;
				}
			}
		}
		throw Failures.notAcceptable(served.get(0), headers.getAcceptableMediaTypes(), path(uriInfo));
	}

	/** Returns the format the client named, or the given one when it named none. */
	public static MediaType named(HttpHeaders headers, MediaType served) {
		MediaType accepted = headers.getAcceptableMediaTypes().get(0);
		return named(accepted) ? stated(accepted) : served;
	}

	private static boolean named(MediaType accepted) {
		return !accepted.isWildcardType() && !accepted.isWildcardSubtype();
	}

	/** A named format is answered as it was asked for, down to its parameters but for its weight. */
	private static MediaType stated(MediaType accepted) {
		Map<String, String> parameters = new LinkedHashMap<>(accepted.getParameters());
		parameters.remove("q");
		return new MediaType(accepted.getType(), accepted.getSubtype(), parameters);
	}

	/** A write answers with the written entity only when the client stated what it accepts. */
	public static boolean wantsBody(HttpHeaders headers) {
		return headers.getRequestHeaders().containsKey(HttpHeaders.ACCEPT);
	}

	public static String path(UriInfo uriInfo) {
		return uriInfo.getRequestUri().getRawPath();
	}
}
