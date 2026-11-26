package com.example.accessingdatarest.rest;

import java.util.List;

import jakarta.ws.rs.HttpMethod;
import jakarta.ws.rs.NotAllowedException;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;
import jakarta.ws.rs.ext.ExceptionMapper;
import jakarta.ws.rs.ext.Provider;

import io.vertx.ext.web.RoutingContext;

/**
 * Reports a method an address does not serve: an address under an entry or under the queries of
 * the repository answers as if it held no resource, anything else as if no endpoint were mapped to
 * it at all.
 */
@Provider
public class UnsupportedMethodMapper implements ExceptionMapper<NotAllowedException> {

	private static final String PROFILE = "/profile";

	private static final String PROFILE_METHODS = "GET, OPTIONS";

	@Context
	UriInfo uriInfo;

	@Context
	HttpHeaders headers;

	@Context
	RoutingContext routing;

	@Override
	public Response toResponse(NotAllowedException exception) {
		String path = Negotiation.path(uriInfo);
		List<MediaType> acceptable = headers.getAcceptableMediaTypes();
		if (path.startsWith(PROFILE)) {
			// The profile is read-only, and that answer is written before the headers it varies on.
			routing.put(HttpConventions.VARY_UNKNOWN, true);
			return Failures.notAllowed(PROFILE_METHODS, path, acceptable).getResponse();
		}
		if (!HttpMethod.OPTIONS.equals(routing.request().method().name()) && path.startsWith("/people/")
				&& (path.startsWith("/people/search") || path.split("/").length > 3)) {
			return Failures.notFound().getResponse();
		}
		return Failures.noEndpoint(path, acceptable).getResponse();
	}
}
