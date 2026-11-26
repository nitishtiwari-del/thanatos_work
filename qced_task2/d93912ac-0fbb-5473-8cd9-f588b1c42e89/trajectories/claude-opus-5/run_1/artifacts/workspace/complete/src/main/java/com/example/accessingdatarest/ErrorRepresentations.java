package com.example.accessingdatarest;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.node.ObjectNode;

import java.time.Instant;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Renders the two kinds of failure report the service writes: the generic one naming the status
 * and the path, and the one describing the exception a request ran into.
 */
public final class ErrorRepresentations {

	private static final Map<Integer, String> REASONS = Map.of(
			400, "Bad Request",
			404, "Not Found",
			405, "Method Not Allowed",
			406, "Not Acceptable",
			409, "Conflict",
			412, "Precondition Failed",
			500, "Internal Server Error");

	private static final DateTimeFormatter TIMESTAMP = DateTimeFormatter
			.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS")
			.withZone(ZoneOffset.UTC);

	private static final DateTimeFormatter CREATED = DateTimeFormatter
			.ofPattern("EEE MMM dd HH:mm:ss 'UTC' yyyy", Locale.US)
			.withZone(ZoneOffset.UTC);

	private ErrorRepresentations() {
	}

	public static String reason(int status) {
		return REASONS.getOrDefault(status, "Error");
	}

	/** The generic report, naming the status and the path the request was made to. */
	public static String report(int status, String path) {
		ObjectNode node = Json.object();
		node.put("timestamp", TIMESTAMP.format(Instant.now()) + "+00:00");
		node.put("status", status);
		node.put("error", reason(status));
		node.put("path", path);
		return Json.compact(node);
	}

	/** The fallback report for clients asking for a page rather than a document. */
	public static String page(int status) {
		return "<html><body><h1>Whitelabel Error Page</h1><p>This application has no explicit "
				+ "mapping for /error, so you are seeing this as a fallback.</p><div id='created'>"
				+ CREATED.format(Instant.now()) + "</div><div>There was an unexpected error (type="
				+ reason(status) + ", status=" + status + ").</div></body></html>";
	}

	/** The report describing an exception, innermost cause first. */
	public static String exception(String message, List<String> causes) {
		ObjectNode node = Json.object();
		node.set("cause", cause(causes, 0));
		node.put("message", message);
		return Json.compact(node);
	}

	private static JsonNode cause(List<String> causes, int index) {
		if (index >= causes.size()) {
			return Json.mapper().nullNode();
		}
		ObjectNode node = Json.object();
		node.set("cause", cause(causes, index + 1));
		node.put("message", causes.get(index));
		return node;
	}
}
