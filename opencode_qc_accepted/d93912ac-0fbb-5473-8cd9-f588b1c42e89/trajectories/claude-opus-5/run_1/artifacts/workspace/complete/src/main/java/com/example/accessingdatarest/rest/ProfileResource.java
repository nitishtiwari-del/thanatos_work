package com.example.accessingdatarest.rest;

import java.util.List;

import jakarta.ws.rs.GET;
import jakarta.ws.rs.HEAD;
import jakarta.ws.rs.OPTIONS;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;

import io.vertx.ext.web.RoutingContext;

/**
 * The profile of the exported repositories: what their entries hold and what can be done with them.
 */
@Path("profile")
public class ProfileResource {

	@Context
	UriInfo uriInfo;

	@Context
	HttpHeaders headers;

	@Context
	RoutingContext routing;

	@GET
	public Response index() {
		MediaType type = Negotiation.best(headers, MediaTypes.PROFILE_TYPES, uriInfo);
		Uris uris = Uris.of(uriInfo);
		if (MediaTypes.JSON_SCHEMA_TYPE.equals(type)) {
			return Responses.body(Representations.profileLinks(uris), type).build();
		}
		return Responses.document(Representations.profile(uris), Response.Status.OK, type);
	}

	@HEAD
	public Response headIndex() {
		return Responses.empty(Negotiation.best(headers, MediaTypes.PROFILE_TYPES, uriInfo));
	}

	@OPTIONS
	public Response optionsIndex() {
		return Responses.options("GET", List.of());
	}

	/**
	 * The metadata of the entries is written in whichever format the client names, as the writers of
	 * the profile formats lay no claim on one.
	 */
	@GET
	@Path("people")
	public Response people() {
		MediaType type = Negotiation.named(headers, MediaTypes.ALPS_JSON_TYPE);
		return Responses.body(MediaTypes.JSON_SCHEMA_TYPE.equals(type) ? Representations.schema()
				: Representations.alps(Uris.of(uriInfo)), type).build();
	}

	@HEAD
	@Path("people")
	public Response headPeople() {
		return Responses.empty(Negotiation.named(headers, MediaTypes.ALPS_JSON_TYPE));
	}

	/**
	 * The profile of a repository is served in its own formats only, which the asking of the methods
	 * it allows does not state; that answer is written before the formats it varies on are known.
	 */
	@OPTIONS
	@Path("people")
	public Response optionsPeople() {
		routing.put(HttpConventions.VARY_UNKNOWN, true);
		throw Failures.notAcceptable(MediaTypes.ALPS_JSON_TYPE, List.of(MediaType.WILDCARD_TYPE),
				Negotiation.path(uriInfo));
	}

	/** No other repository is exported. */
	@GET
	@Path("{repository}")
	public Response unknownRepository() {
		throw Failures.failed(Response.Status.INTERNAL_SERVER_ERROR, "Internal Server Error",
				Negotiation.path(uriInfo), headers.getAcceptableMediaTypes());
	}
}
