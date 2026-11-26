package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.node.ObjectNode;
import jakarta.ws.rs.DELETE;
import jakarta.ws.rs.GET;
import jakarta.ws.rs.HEAD;
import jakarta.ws.rs.HeaderParam;
import jakarta.ws.rs.OPTIONS;
import jakarta.ws.rs.PATCH;
import jakarta.ws.rs.POST;
import jakarta.ws.rs.PUT;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.PathParam;
import jakarta.ws.rs.container.ContainerRequestContext;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;

import java.net.URI;
import java.time.format.DateTimeFormatter;
import java.time.format.DateTimeParseException;
import java.util.List;

/**
 * The exported {@code people} repository: its collection, the people in it and the queries it
 * answers.
 */
@Path("/people")
public class PeopleResource {

	/** The path segment under the collection that the repository's queries live below. */
	private static final String SEARCH = "search";

	private static final String QUERY_METHOD = "findByLastName";

	private static final String COLLECTION_METHODS = "HEAD,POST,GET,OPTIONS";

	private static final String ITEM_METHODS = "HEAD,DELETE,GET,OPTIONS,PUT,PATCH";

	private static final List<String> PATCH_TYPES = List.of(RepresentationType.MERGE_PATCH,
			RepresentationType.JSON_PATCH, RepresentationType.JSON);

	/** The methods the HTTP layer knows about, offered where the repository knows of no resource. */
	private static final String SERVLET_METHODS = "GET, HEAD, POST, PUT, DELETE, OPTIONS, PATCH";

	private final PersonRepository repository;

	private final PersonPayloads payloads;

	PeopleResource(PersonRepository repository, PersonPayloads payloads) {
		this.repository = repository;
		this.payloads = payloads;
	}

	@GET
	public Response readCollection(@Context UriInfo uriInfo, @Context ContainerRequestContext request,
			@HeaderParam(HttpHeaders.ACCEPT) String accept) {
		String type = RepresentationNegotiator.chooseRepositoryType(accept,
				List.of(RepresentationType.URI_LIST));
		PageParameters parameters = PageParameters.of(uriInfo.getQueryParameters(),
				uriInfo.getRequestUri().getRawQuery());
		List<Person> people = repository.findAll(parameters.orders(), parameters.offset(),
				parameters.size());
		PersonRepresentations representations = representations(uriInfo);
		if (type.startsWith(RepresentationType.URI_LIST)) {
			request.setProperty(ResponseWireFilter.SUPPRESS_CONTENT_TYPE, Boolean.TRUE);
			return Response.ok(representations.uriList(people, parameters, repository.count())).build();
		}
		return represented(representations.page(people, parameters, repository.count()), type);
	}

	@HEAD
	public Response headCollection(@Context UriInfo uriInfo) {
		return Response.noContent()
				.header("Link", representations(uriInfo).collectionLinks().asLinkHeader())
				.build();
	}

	@OPTIONS
	public Response optionsCollection() {
		return Response.ok().header("Allow", COLLECTION_METHODS).build();
	}

	@POST
	public Response create(byte[] body, @Context UriInfo uriInfo,
			@HeaderParam(HttpHeaders.CONTENT_TYPE) String contentType,
			@HeaderParam(HttpHeaders.ACCEPT) String accept) {
		Person person = repository.save(payloads.create(body, contentType));
		PersonRepresentations representations = representations(uriInfo);
		Response.ResponseBuilder builder = Response.status(201)
				.header(HttpHeaders.LOCATION, representations.itemHref(person.getId()));
		return written(builder, 201, person, representations, accept);
	}

	@GET
	@Path("{id}")
	public Response readItem(@PathParam("id") String id, @Context UriInfo uriInfo,
			@HeaderParam(HttpHeaders.ACCEPT) String accept,
			@HeaderParam("If-Modified-Since") String ifModifiedSince) {
		String type = RepresentationNegotiator.chooseRepositoryType(accept, List.of());
		PersonRepresentations representations = representations(uriInfo);
		if (SEARCH.equals(id)) {
			return represented(representations.searchIndex(requestHref(uriInfo)), type);
		}
		Person person = required(id);
		if (isUnmodifiedSince(ifModifiedSince)) {
			return Response.status(304).build();
		}
		return represented(representations.item(person), type);
	}

	@HEAD
	@Path("{id}")
	public Response headItem(@PathParam("id") String id, @Context UriInfo uriInfo) {
		if (SEARCH.equals(id)) {
			return Response.noContent().build();
		}
		Hal links = representations(uriInfo).itemLinks(required(id));
		return Response.noContent().header("Link", links.asLinkHeader()).build();
	}

	@OPTIONS
	@Path("{id}")
	public Response optionsItem(@PathParam("id") String id) {
		if (SEARCH.equals(id)) {
			return Response.ok().header("Allow", "GET").build();
		}
		Response.ResponseBuilder builder = Response.ok().header("Allow", ITEM_METHODS);
		PATCH_TYPES.forEach(type -> builder.header("Accept-Patch", type));
		return builder.build();
	}

	/**
	 * Writes the person anew. The representation sent replaces the stored one in full, so a
	 * property left out of it is cleared.
	 */
	@PUT
	@Path("{id}")
	public Response replaceItem(@PathParam("id") String id, byte[] body, @Context UriInfo uriInfo,
			@HeaderParam(HttpHeaders.CONTENT_TYPE) String contentType,
			@HeaderParam(HttpHeaders.ACCEPT) String accept,
			@HeaderParam("If-Match") String ifMatch) {
		long identifier = identifier(id);
		requireVersion(ifMatch);
		Person replacement = payloads.replace(body, contentType);
		if (repository.findById(identifier).isEmpty()) {
			throw RepositoryFailureException.vanished(identifier);
		}
		replacement.setId(identifier);
		Person person = repository.save(replacement);
		PersonRepresentations representations = representations(uriInfo);
		Response.ResponseBuilder builder = Response.status(204)
				.header(HttpHeaders.LOCATION, representations.itemHref(person.getId()));
		return written(builder, 200, person, representations, accept);
	}

	/** Writes only the properties the payload carries, leaving the others as they were. */
	@PATCH
	@Path("{id}")
	public Response patchItem(@PathParam("id") String id, byte[] body, @Context UriInfo uriInfo,
			@HeaderParam(HttpHeaders.CONTENT_TYPE) String contentType,
			@HeaderParam(HttpHeaders.ACCEPT) String accept,
			@HeaderParam("If-Match") String ifMatch) {
		requireVersion(ifMatch);
		Person person = repository.save(payloads.patch(body, contentType, required(id)));
		return written(Response.status(204), 200, person, representations(uriInfo), accept);
	}

	@DELETE
	@Path("{id}")
	public Response deleteItem(@PathParam("id") String id, @Context UriInfo uriInfo,
			@HeaderParam(HttpHeaders.ACCEPT) String accept,
			@HeaderParam("If-Match") String ifMatch) {
		requireVersion(ifMatch);
		Person person = required(id);
		repository.delete(person);
		return written(Response.status(204), 200, person, representations(uriInfo), accept);
	}

	@GET
	@Path("{id}/{name}")
	public Response readQuery(@PathParam("id") String id, @PathParam("name") String name,
			@Context UriInfo uriInfo, @HeaderParam(HttpHeaders.ACCEPT) String accept) {
		requireQuery(id, name);
		String type = RepresentationNegotiator.chooseRepositoryType(accept, List.of());
		List<String> values = uriInfo.getQueryParameters().get("name");
		List<Person> people = repository
				.findByLastName(values == null ? null : String.join(",", values));
		PersonRepresentations representations = representations(uriInfo);
		return represented(representations.queryResult(people, requestHref(uriInfo)), type);
	}

	@HEAD
	@Path("{id}/{name}")
	public Response headQuery(@PathParam("id") String id, @PathParam("name") String name) {
		requireQuery(id, name);
		return Response.noContent().build();
	}

	@OPTIONS
	@Path("{id}/{name}")
	public Response optionsQuery(@PathParam("id") String id, @PathParam("name") String name) {
		if (isQuery(id, name)) {
			return Response.ok().header("Allow", "GET").build();
		}
		return Response.status(404).header("Allow", SERVLET_METHODS).build();
	}

	private PersonRepresentations representations(UriInfo uriInfo) {
		return new PersonRepresentations(RequestUris.base(uriInfo));
	}

	private static Response represented(ObjectNode node, String type) {
		return Response.ok(Json.indented(node)).header(HttpHeaders.CONTENT_TYPE, type).build();
	}

	/**
	 * A client that said what it would accept is written the state it has just changed; one that
	 * said nothing is only told that the change happened.
	 */
	private static Response written(Response.ResponseBuilder builder, int statusWithBody,
			Person person, PersonRepresentations representations, String accept) {
		if (accept == null || accept.isBlank()) {
			return builder.build();
		}
		String type = RepresentationNegotiator.chooseRepositoryType(accept, List.of());
		return builder.status(statusWithBody)
				.header(HttpHeaders.CONTENT_TYPE, type)
				.entity(Json.indented(representations.item(person)))
				.build();
	}

	private Person required(String id) {
		return repository.findById(identifier(id)).orElseThrow(ResourceNotFoundException::new);
	}

	private static long identifier(String id) {
		try {
			return Long.parseLong(id);
		}
		catch (NumberFormatException ex) {
			throw RepositoryFailureException.notAnIdentifier(id);
		}
	}

	/** Only the one query the repository declares lives below the search resource. */
	private static boolean isQuery(String id, String name) {
		return SEARCH.equals(id) && QUERY_METHOD.equals(name);
	}

	private static void requireQuery(String id, String name) {
		if (!isQuery(id, name)) {
			throw new ResourceNotFoundException();
		}
	}

	/**
	 * The person representation carries no version, so a write made conditional on one can never
	 * be the write the client meant.
	 */
	private static void requireVersion(String ifMatch) {
		if (ifMatch != null) {
			throw new VersionMismatchException(ifMatch);
		}
	}

	/**
	 * The person representation carries no timestamp of its own, so a client that has read it
	 * before has read all there is of it.
	 */
	private static boolean isUnmodifiedSince(String ifModifiedSince) {
		if (ifModifiedSince == null) {
			return false;
		}
		try {
			DateTimeFormatter.RFC_1123_DATE_TIME.parse(ifModifiedSince);
			return true;
		}
		catch (DateTimeParseException ex) {
			return false;
		}
	}

	/** The address the request was made to, query string and all. */
	private static String requestHref(UriInfo uriInfo) {
		URI requestUri = uriInfo.getRequestUri();
		String href = RequestUris.base(uriInfo) + requestUri.getRawPath();
		return requestUri.getRawQuery() == null ? href : href + '?' + requestUri.getRawQuery();
	}
}
