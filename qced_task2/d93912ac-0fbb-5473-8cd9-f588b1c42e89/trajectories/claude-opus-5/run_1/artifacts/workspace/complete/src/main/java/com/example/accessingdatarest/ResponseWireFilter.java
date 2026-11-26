package com.example.accessingdatarest;

import io.vertx.core.http.HttpServerResponse;
import jakarta.ws.rs.container.ContainerRequestContext;
import jakarta.ws.rs.container.ContainerResponseContext;
import jakarta.ws.rs.core.HttpHeaders;
import org.jboss.resteasy.reactive.server.ServerResponseFilter;

import java.util.List;
import java.util.Locale;
import java.util.Set;

/**
 * Writes the response headers in the order the service has always written them, with the reason
 * phrase left off the status line.
 * <p>
 * The {@code Vary} headers announcing that a resource is negotiated accompany every answer the
 * routing layer did not reject out of hand, and a body addressed through a path the client could
 * mistake for a download is marked as one to be shown inline.
 */
public class ResponseWireFilter {

	/** Requests whose answer must not announce negotiation, set as a request property. */
	public static final String SUPPRESS_VARY = ResponseWireFilter.class.getName() + ".suppressVary";

	/** Requests whose answer carries a body of no declared type, set as a request property. */
	public static final String SUPPRESS_CONTENT_TYPE = ResponseWireFilter.class.getName()
			+ ".suppressContentType";

	private static final List<String> VARY = List.of("Origin", "Access-Control-Request-Method",
			"Access-Control-Request-Headers");

	private static final List<String> ORDER = List.of("Allow", "Accept-Patch", "Accept", "Link",
			"Location", "ETag", "Content-Disposition", "Content-Type", "Content-Language");

	/** Extensions a body may be addressed through without being mistaken for a download. */
	private static final Set<String> SAFE_EXTENSIONS = Set.of("txt", "text", "yml", "properties",
			"csv", "json", "xml", "atom", "rss", "png", "jpe", "jpeg", "jpg", "gif", "wbmp", "bmp",
			"ico", "tiff", "tif", "webp", "svg", "mp3", "mp4", "wav", "avi", "mpeg", "mov");

	@ServerResponseFilter
	public void shape(ContainerRequestContext request, ContainerResponseContext response,
			HttpServerResponse wire) {
		wire.setStatusCode(response.getStatus()).setStatusMessage("");
		if (announcesNegotiation(request, response)) {
			VARY.forEach(value -> wire.headers().add("Vary", value));
		}
		if (isMistakableForDownload(request, response)) {
			response.getHeaders().putSingle("Content-Disposition", "inline;filename=f.txt");
		}
		for (String name : ORDER) {
			List<Object> values = response.getHeaders().remove(name);
			if (values != null) {
				values.forEach(value -> wire.headers().add(name, String.valueOf(value)));
			}
		}
		if (request.getProperty(SUPPRESS_CONTENT_TYPE) != null) {
			wire.headersEndHandler(ignored -> wire.headers().remove(HttpHeaders.CONTENT_TYPE));
		}
	}

	private boolean announcesNegotiation(ContainerRequestContext request,
			ContainerResponseContext response) {
		return response.getStatus() != 405 && request.getProperty(SUPPRESS_VARY) == null;
	}

	private boolean isMistakableForDownload(ContainerRequestContext request,
			ContainerResponseContext response) {
		if (response.getEntity() == null || isRedirection(response.getStatus())) {
			return false;
		}
		Object contentType = response.getHeaders().getFirst("Content-Type");
		if (contentType == null || !String.valueOf(contentType).startsWith("application/")) {
			return false;
		}
		return !isSafeExtension(extensionOf(request.getUriInfo().getPath()));
	}

	private static boolean isRedirection(int status) {
		return status >= 300 && status < 400;
	}

	private static String extensionOf(String path) {
		String filename = path.substring(path.lastIndexOf('/') + 1);
		int dot = filename.lastIndexOf('.');
		return dot < 0 ? "" : filename.substring(dot + 1);
	}

	private static boolean isSafeExtension(String extension) {
		return extension.isEmpty() || SAFE_EXTENSIONS.contains(extension.toLowerCase(Locale.ENGLISH));
	}
}
