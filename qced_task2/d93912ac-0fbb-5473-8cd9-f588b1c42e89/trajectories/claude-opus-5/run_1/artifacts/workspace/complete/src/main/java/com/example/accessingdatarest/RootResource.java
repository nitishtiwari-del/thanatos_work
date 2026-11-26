package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.node.ObjectNode;
import jakarta.ws.rs.GET;
import jakarta.ws.rs.HEAD;
import jakarta.ws.rs.HeaderParam;
import jakarta.ws.rs.OPTIONS;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;

import java.util.List;

/**
 * The entry point of the service: the repositories it exports and its own profile.
 */
@Path("/")
public class RootResource {

	@GET
	public Response index(@Context UriInfo uriInfo, @HeaderParam(HttpHeaders.ACCEPT) String accept) {
		String type = RepresentationNegotiator.chooseRepositoryType(accept, List.of());
		PersonRepresentations people = new PersonRepresentations(RequestUris.base(uriInfo));
		ProfileRepresentations profile = new ProfileRepresentations(RequestUris.base(uriInfo));
		ObjectNode node = Json.object();
		node.set("_links", new Hal()
				.template("people", people.collectionHref() + "{?page,size,sort*}")
				.link("profile", profile.selfHref())
				.asLinksObject());
		return Response.ok(Json.indented(node)).header(HttpHeaders.CONTENT_TYPE, type).build();
	}

	@HEAD
	public Response headIndex() {
		return Response.noContent().build();
	}

	@OPTIONS
	public Response optionsIndex() {
		return Response.ok().header("Allow", "GET").build();
	}
}
