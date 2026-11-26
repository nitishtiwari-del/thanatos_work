package com.example.accessingdatarest.rest;

import java.util.List;

import jakarta.inject.Inject;
import jakarta.ws.rs.DELETE;
import jakarta.ws.rs.GET;
import jakarta.ws.rs.HEAD;
import jakarta.ws.rs.OPTIONS;
import jakarta.ws.rs.PATCH;
import jakarta.ws.rs.POST;
import jakarta.ws.rs.PUT;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.PathParam;
import jakarta.ws.rs.QueryParam;
import jakarta.ws.rs.core.Context;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;
import jakarta.ws.rs.core.UriInfo;

import io.vertx.ext.web.RoutingContext;

import com.example.accessingdatarest.Person;
import com.example.accessingdatarest.PersonService;

/**
 * The people exported by the repository: the collection, its entries and its queries.
 */
@Path("people")
public class PeopleResource {

	private static final String COLLECTION_METHODS = "HEAD,POST,GET,OPTIONS";

	private static final String ITEM_METHODS = "HEAD,DELETE,GET,OPTIONS,PUT,PATCH";

	/** The methods the server states for an address it routes but serves no endpoint for. */
	private static final String SERVER_METHODS = "GET, HEAD, POST, PUT, DELETE, OPTIONS, PATCH";

	/**
	 * What a replacement of an entry that is not stored is answered with: the store refuses to write
	 * a row that another transaction is expected to have written already.
	 */
	private static final String STALE = "Row was updated or deleted by another transaction "
			+ "(or unsaved-value mapping was incorrect): [" + Person.class.getName() + "#%s]";

	@Inject
	PersonService people;

	@Context
	UriInfo uriInfo;

	@Context
	HttpHeaders headers;

	@Context
	RoutingContext routing;

	@GET
	public Response list() {
		MediaType type = Negotiation.best(headers, MediaTypes.COLLECTION_TYPES, uriInfo);
		if (MediaTypes.URI_LIST_TYPE.isCompatible(type)) {
			// The writer of a list of URIs leaves the format of the answer unnamed.
			routing.put(HttpConventions.TYPE_UNNAMED, true);
		}
		PageParameters parameters = PageParameters.of(uriInfo, Representations.PERSON_PROPERTIES);
		PersonService.Slice slice = people.page(parameters.number(), parameters.size(), parameters.orderBy());
		return Responses.document(Representations.page(slice.content(), slice.total(), parameters, uris()),
				Response.Status.OK, type);
	}

	@HEAD
	public Response headCollection() {
		return Responses.head(Representations.collectionLinks(requestUri(), uris()));
	}

	@OPTIONS
	public Response optionsCollection() {
		return Responses.options(COLLECTION_METHODS, List.of());
	}

	@POST
	public Response create(byte[] payload) {
		if (MediaTypes.URI_LIST_TYPE.isCompatible(contentType())) {
			// A list of URIs names the entries of an association to write, and a person holds none.
			throw Failures.failed(Response.Status.INTERNAL_SERVER_ERROR, "Internal Server Error",
					Negotiation.path(uriInfo), headers.getAcceptableMediaTypes());
		}
		Person person = people.create(PersonPayloads.create(payload, contentType()));
		return written(person, Response.Status.CREATED, true);
	}

	@GET
	@Path("{id}")
	public Response get(@PathParam("id") String id) {
		return Responses.document(Representations.person(require(id), uris()), Response.Status.OK, served());
	}

	@HEAD
	@Path("{id}")
	public Response headItem(@PathParam("id") String id) {
		return Responses.head(Representations.personLinks(require(id), uris()));
	}

	@OPTIONS
	@Path("{id}")
	public Response optionsItem() {
		return Responses.options(ITEM_METHODS, MediaTypes.PATCH_TYPES);
	}

	@PUT
	@Path("{id}")
	public Response replace(@PathParam("id") String id, byte[] payload) {
		unconditional();
		MediaType contentType = contentType();
		Person person = people.write(identifier(id),
				stored -> PersonPayloads.replace(stored, payload, contentType));
		if (person == null) {
			throw Failures.refusedPayload(Response.Status.CONFLICT, STALE.formatted(id), STALE.formatted(id));
		}
		return written(person, Response.Status.OK, true);
	}

	@PATCH
	@Path("{id}")
	public Response patch(@PathParam("id") String id, byte[] payload) {
		unconditional();
		MediaType contentType = contentType();
		Person person = people.write(identifier(id), stored -> {
			if (MediaTypes.isJsonPatch(contentType)) {
				PersonPayloads.patch(stored, payload);
			}
			else {
				PersonPayloads.merge(stored, payload, contentType);
			}
		});
		return written(found(person), Response.Status.OK, false);
	}

	@DELETE
	@Path("{id}")
	public Response delete(@PathParam("id") String id) {
		unconditional();
		return written(found(people.delete(identifier(id))), Response.Status.OK, false);
	}

	@GET
	@Path("search")
	public Response searchIndex() {
		return Responses.document(Representations.searchIndex(requestUri(), uris()), Response.Status.OK, served());
	}

	@HEAD
	@Path("search")
	public Response headSearchIndex() {
		return Responses.head(List.of());
	}

	@OPTIONS
	@Path("search")
	public Response optionsSearchIndex() {
		return Responses.options("GET", List.of());
	}

	@GET
	@Path("search/findByLastName")
	public Response findByLastName(@QueryParam("name") String name) {
		List<Person> found = people.findByLastName(name);
		return Responses.document(Representations.queryResult(found, requestUri(), uris()), Response.Status.OK,
				served());
	}

	@HEAD
	@Path("search/findByLastName")
	public Response headFindByLastName() {
		return Responses.head(List.of());
	}

	@OPTIONS
	@Path("search/findByLastName")
	public Response optionsFindByLastName() {
		return Responses.options("GET", List.of());
	}

	/** The repository exports no other query. */
	@GET
	@Path("search/{query}")
	public Response unknownQuery() {
		throw Failures.notFound();
	}

	/**
	 * The server states the methods it serves itself for an address no query is mapped to, while the
	 * repository answers that it holds no such query.
	 */
	@OPTIONS
	@Path("search/{query}")
	public Response optionsUnknownQuery() {
		return Response.status(Response.Status.NOT_FOUND).header(HttpHeaders.ALLOW, SERVER_METHODS).build();
	}

	/** A person holds no resource of its own to follow. */
	@GET
	@Path("{id}/{property}")
	public Response unknownProperty(@PathParam("id") String id) {
		if (id.isEmpty()) {
			throw Failures.noEndpoint(Negotiation.path(uriInfo), headers.getAcceptableMediaTypes());
		}
		throw Failures.notFound();
	}

	/**
	 * Answers a write with the written entity when the client stated what it accepts, and with its
	 * location alone otherwise; a creation is reported as such either way, while any other write
	 * that answers nothing is reported as holding no content.
	 */
	private Response written(Person person, Response.Status status, boolean located) {
		Response.ResponseBuilder response = Negotiation.wantsBody(headers)
				? Responses.body(Representations.person(person, uris()), served()).status(status)
				: Response.status(status == Response.Status.CREATED ? status : Response.Status.NO_CONTENT);
		if (located) {
			response.header(HttpHeaders.LOCATION, uris().person(person.getId()));
		}
		return response.build();
	}

	/** An entry carries no version, so a write asked to hold one cannot be carried out. */
	private void unconditional() {
		String version = headers.getHeaderString(HttpHeaders.IF_MATCH);
		if (version != null) {
			throw Failures.versionMismatch(version);
		}
	}

	private Person require(String id) {
		return found(people.find(identifier(id)));
	}

	private Person found(Person person) {
		if (person == null) {
			throw Failures.notFound();
		}
		return person;
	}

	private long identifier(String id) {
		try {
			return Long.parseLong(id);
		}
		catch (NumberFormatException ex) {
			throw Failures.refusedPayload(Response.Status.INTERNAL_SERVER_ERROR,
					"Failed to convert from type [java.lang.String] to type [java.lang.Long] for value [" + id + "]",
					ex.getMessage());
		}
	}

	private MediaType contentType() {
		return headers.getMediaType();
	}

	private MediaType served() {
		return Negotiation.best(headers, MediaTypes.ENTITY_TYPES, uriInfo);
	}

	private Uris uris() {
		return Uris.of(uriInfo);
	}

	private String requestUri() {
		return uriInfo.getRequestUri().toString();
	}
}
