package com.example.accessingdatarest;

import io.vertx.core.http.HttpServerRequest;
import jakarta.ws.rs.NotAllowedException;
import jakarta.ws.rs.NotFoundException;
import jakarta.ws.rs.container.ContainerRequestContext;
import jakarta.ws.rs.core.Response;
import org.hibernate.JDBCException;
import org.jboss.resteasy.reactive.server.ServerExceptionMapper;

import java.util.List;
import java.util.Set;

/**
 * Turns the refusals the resources and the routing layer raise into the answers the service has
 * always written for them.
 */
public class ExceptionMappers {

	/** The methods the HTTP layer itself knows about, offered when it rejects a request. */
	private static final String SERVLET_METHODS = "HEAD, DELETE, POST, GET, OPTIONS, PUT";

	private static final Set<String> WRITE_METHODS = Set.of("POST", "PUT", "PATCH", "DELETE");

	@ServerExceptionMapper
	public Response resourceNotFound(ResourceNotFoundException exception) {
		return Response.status(404).build();
	}

	@ServerExceptionMapper
	public Response report(ErrorReportException exception, ContainerRequestContext request,
			HttpServerRequest wire) {
		return reported(exception.status(), request, wire).build();
	}

	@ServerExceptionMapper
	public Response failure(RepositoryFailureException exception) {
		return Response.status(exception.status())
				.header("Content-Type", RepresentationType.JSON)
				.entity(ErrorRepresentations.exception(exception.getMessage(), exception.causes()))
				.build();
	}

	@ServerExceptionMapper
	public Response noAcceptableRepresentation(NoAcceptableRepresentationException exception,
			ContainerRequestContext request, HttpServerRequest wire) {
		return reported(406, request, wire)
				.header("Accept", String.join(", ", exception.offered()))
				.build();
	}

	/**
	 * An {@code Accept} header that is not a media type is not negotiated over at all: the request
	 * fails before the resource, and before the answer could announce how it was negotiated.
	 */
	@ServerExceptionMapper
	public Response unparseableRepresentationType(UnparseableRepresentationTypeException exception,
			ContainerRequestContext request) {
		request.setProperty(ResponseWireFilter.SUPPRESS_VARY, Boolean.TRUE);
		return Response.status(500).build();
	}

	@ServerExceptionMapper
	public Response versionMismatch(VersionMismatchException exception) {
		return Response.status(412).header("ETag", exception.tag()).build();
	}

	/** A write the database would not take leaves the repository in conflict with the request. */
	@ServerExceptionMapper
	public Response databaseFailure(JDBCException exception) {
		String statement = exception.getMessage();
		String message = statement + "; SQL [" + exception.getSQL() + "]";
		return failure(new RepositoryFailureException(409, message,
				List.of(statement, exception.getSQLException().getMessage())));
	}

	@ServerExceptionMapper
	public Response notFound(NotFoundException exception, ContainerRequestContext request,
			HttpServerRequest wire) {
		return unrouted(request, wire);
	}

	/**
	 * The profile resources answer that a method is not theirs; the repository resources leave
	 * such a request looking like one for a resource that is not there.
	 */
	@ServerExceptionMapper
	public Response notAllowed(NotAllowedException exception, ContainerRequestContext request,
			HttpServerRequest wire) {
		if (!"TRACE".equals(request.getMethod()) && wire.path().startsWith("/profile")) {
			String allowed = exception.getResponse().getHeaderString("Allow");
			return reported(405, request, wire)
					.header("Allow", allowed == null ? "GET, OPTIONS" : allowed)
					.build();
		}
		return unrouted(request, wire);
	}

	/**
	 * A request the routing layer could not place. Tracing is turned down by the HTTP layer, a
	 * write nested under a repository resource is simply missing, and anything else is reported as
	 * not found.
	 */
	private Response unrouted(ContainerRequestContext request, HttpServerRequest wire) {
		if ("TRACE".equals(request.getMethod())) {
			return Response.status(405).header("Allow", SERVLET_METHODS).build();
		}
		if (isMissingRepositoryResource(wire.path(), request.getMethod())) {
			return Response.status(404).build();
		}
		return reported(404, request, wire).build();
	}

	private Response.ResponseBuilder reported(int status, ContainerRequestContext request,
			HttpServerRequest wire) {
		return ErrorPayload.reported(status, wire.path(), request.getHeaderString("Accept"));
	}

	/**
	 * Whether the path addresses something the repository resources could hold but do not: a
	 * property or a related resource of an entity, or a write to one of the resources they read.
	 */
	private static boolean isMissingRepositoryResource(String path, String method) {
		String[] segments = path.split("/", -1);
		for (int i = 1; i < segments.length; i++) {
			if (segments[i].isEmpty()) {
				return false;
			}
		}
		if (segments.length < 4 || !"people".equals(segments[1])) {
			return false;
		}
		return segments.length > 4 || WRITE_METHODS.contains(method);
	}
}
