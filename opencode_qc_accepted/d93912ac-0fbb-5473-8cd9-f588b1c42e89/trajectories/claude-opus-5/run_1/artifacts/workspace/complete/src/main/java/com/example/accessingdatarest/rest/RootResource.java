package com.example.accessingdatarest.rest;

import java.util.List;

import jakarta.ws.rs.GET;
import jakarta.ws.rs.HEAD;
import jakarta.ws.rs.OPTIONS;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;

/**
 * The index of the exported repositories.
 */
@Path("/")
public class RootResource {

	@Context
	UriInfo uriInfo;

	@Context
	HttpHeaders headers;

	@GET
	public Response get() {
		return Responses.document(Representations.root(Uris.of(uriInfo)), Response.Status.OK,
				Negotiation.best(headers, MediaTypes.ENTITY_TYPES, uriInfo));
	}

	@HEAD
	public Response head() {
		return Responses.head(List.of());
	}

	@OPTIONS
	public Response options() {
		return Responses.options("GET", List.of());
	}
}
