package com.example.accessingdatarest.rest;

import java.nio.charset.StandardCharsets;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.List;
import java.util.Locale;

import com.fasterxml.jackson.databind.node.JsonNodeFactory;
import com.fasterxml.jackson.databind.node.ObjectNode;

import jakarta.ws.rs.core.MediaType;

/**
 * The report returned for a request that no endpoint answered, rendered in the format the client
 * asked for: a page for a browser, a document for anything that reads JSON, nothing otherwise.
 */
public final class ErrorDocuments {

	private static final DateTimeFormatter TIMESTAMP = DateTimeFormatter
			.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS'+00:00'", Locale.ROOT);

	private static final DateTimeFormatter PAGE_TIMESTAMP = DateTimeFormatter
			.ofPattern("EEE MMM dd HH:mm:ss 'UTC' yyyy", Locale.US);

	private static final String PAGE = "<html><body><h1>Whitelabel Error Page</h1>"
			+ "<p>This application has no explicit mapping for /error, so you are seeing this as a fallback.</p>"
			+ "<div id='created'>%s</div>"
			+ "<div>There was an unexpected error (type=%s, status=%d).</div></body></html>";

	private ErrorDocuments() {
	}

	/** The rendered report, with an empty body if the client accepts no format it can be written in. */
	public record Rendering(MediaType type, String language, byte[] body) {

		static Rendering empty() {
			return new Rendering(null, null, new byte[0]);
		}
	}

	public static Rendering render(int status, String reason, String path, List<MediaType> acceptable) {
		for (MediaType accepted : acceptable) {
			if (MediaType.TEXT_HTML_TYPE.equals(stripParameters(accepted))) {
				return new Rendering(MediaType.TEXT_HTML_TYPE.withCharset(StandardCharsets.UTF_8.name()), "en-US",
						page(status, reason));
			}
			if (MediaTypes.isJson(accepted)) {
				return new Rendering(accepted, null, document(status, reason, path));
			}
			if (accepted.isWildcardType() || ("application".equals(accepted.getType()) && accepted.isWildcardSubtype())) {
				return new Rendering(MediaType.APPLICATION_JSON_TYPE, null, document(status, reason, path));
			}
		}
		return Rendering.empty();
	}

	private static byte[] document(int status, String reason, String path) {
		ObjectNode document = JsonNodeFactory.instance.objectNode();
		document.put("timestamp", OffsetDateTime.now(ZoneOffset.UTC).format(TIMESTAMP));
		document.put("status", status);
		document.put("error", reason);
		document.put("path", path);
		return Documents.renderCompact(document);
	}

	private static byte[] page(int status, String reason) {
		String created = OffsetDateTime.now(ZoneOffset.UTC).format(PAGE_TIMESTAMP);
		return PAGE.formatted(created, reason, status).getBytes(StandardCharsets.UTF_8);
	}

	private static MediaType stripParameters(MediaType type) {
		return new MediaType(type.getType(), type.getSubtype());
	}
}
