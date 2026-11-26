package com.example.accessingdatarest;

import jakarta.ws.rs.GET;
import jakarta.ws.rs.HeaderParam;
import jakarta.ws.rs.OPTIONS;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.PathParam;
import jakarta.ws.rs.container.ContainerRequestContext;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;

import java.util.List;

/**
 * The profile of the service: the repositories it describes, and for each of them the application
 * level profile semantics and the JSON schema of the representation it exports.
 */
@Path("/profile")
public class ProfileResource {

	private static final String PEOPLE = "people";

	/**
	 * The representations the profile index offers, named back to a client it cannot serve. The
	 * two the repository's own project named after itself are listed as they always have been.
	 */
	private static final List<String> ADVERTISED = List.of(RepresentationType.HAL_JSON,
			RepresentationType.VND_HAL_JSON, RepresentationType.JSON, RepresentationType.SCHEMA_JSON,
			RepresentationType.JSON_PATCH, RepresentationType.MERGE_PATCH,
			"application/x-spring-data-verbose+json", "application/x-spring-data-compact+json",
			RepresentationType.HAL_FORMS_JSON, "application/*+json");

	@GET
	public Response index(@Context UriInfo uriInfo, @HeaderParam(HttpHeaders.ACCEPT) String accept) {
		String type = RepresentationNegotiator.choose(accept, RepresentationType.HAL_JSON,
				candidate -> candidate.isJsonCompatible()
						&& !candidate.matches(RepresentationType.HAL_FORMS_JSON),
				ADVERTISED);
		ProfileRepresentations profile = new ProfileRepresentations(RequestUris.base(uriInfo));
		return Response.ok(Json.indented(profile.index(isHypertext(type))))
				.header(HttpHeaders.CONTENT_TYPE, type)
				.build();
	}

	@OPTIONS
	public Response optionsIndex() {
		return Response.ok().header("Allow", "GET").build();
	}

	@GET
	@Path("{repository}")
	public Response metadata(@PathParam("repository") String repository, @Context UriInfo uriInfo,
			@HeaderParam(HttpHeaders.ACCEPT) String accept) {
		if (!PEOPLE.equals(repository)) {
			throw new ErrorReportException(500);
		}
		String type = metadataType(accept);
		ProfileRepresentations profile = new ProfileRepresentations(RequestUris.base(uriInfo));
		boolean schema = RepresentationType.SCHEMA_JSON.equals(type);
		return Response
				.ok(Json.indented(schema ? profile.jsonSchema() : profile.applicationLevelProfile()))
				.header(HttpHeaders.CONTENT_TYPE, type)
				.build();
	}

	/**
	 * Metadata is written as whatever the client asked for, there being no serialisation of it the
	 * client could be offered instead.
	 */
	@OPTIONS
	@Path("{repository}")
	public Response optionsMetadata(@Context ContainerRequestContext request) {
		request.setProperty(ResponseWireFilter.SUPPRESS_VARY, Boolean.TRUE);
		throw new NoAcceptableRepresentationException(List.of(RepresentationType.ALPS_JSON));
	}

	/**
	 * Metadata is written as whatever the client most prefers, except that a family of text
	 * formats names no one way of writing it.
	 */
	private static String metadataType(String accept) {
		List<RepresentationType> requested = RepresentationType.parseAll(accept);
		if (requested.isEmpty()) {
			return RepresentationType.ALPS_JSON;
		}
		RepresentationType preferred = requested.get(0);
		if (preferred.isHtmlCompatible() && !"html".equals(preferred.subtype())) {
			throw new ErrorReportException(500);
		}
		return preferred.isWildcard() ? RepresentationType.ALPS_JSON : preferred.writableValue();
	}

	/** Only the hypertext flavours of JSON carry the links as an object keyed by relation. */
	private static boolean isHypertext(String type) {
		String baseType = type.split(";")[0];
		return RepresentationType.REPOSITORY_TYPES.contains(baseType);
	}
}
