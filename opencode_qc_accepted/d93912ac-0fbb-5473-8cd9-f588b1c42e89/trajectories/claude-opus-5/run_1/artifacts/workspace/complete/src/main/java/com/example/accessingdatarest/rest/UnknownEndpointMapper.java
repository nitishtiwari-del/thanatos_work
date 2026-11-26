package com.example.accessingdatarest.rest;

import jakarta.ws.rs.NotFoundException;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;
import jakarta.ws.rs.ext.ExceptionMapper;
import jakarta.ws.rs.ext.Provider;

/**
 * Reports a request sent to an address no endpoint answers.
 */
@Provider
public class UnknownEndpointMapper implements ExceptionMapper<NotFoundException> {

	@Context
	UriInfo uriInfo;

	@Context
	HttpHeaders headers;

	@Override
	public Response toResponse(NotFoundException exception) {
		return Failures.noEndpoint(Negotiation.path(uriInfo), headers.getAcceptableMediaTypes()).getResponse();
	}
}
