package io.spring.api.http;

import com.fasterxml.jackson.databind.ObjectMapper;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.MutableHttpResponse;
import jakarta.inject.Singleton;
import java.time.Clock;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * The original's error page: the JSON error document, Boot's whitelabel HTML page and the answers a
 * direct request to /error produced. Reached through sendError, which is why 404, 403 and 500
 * answers carry it while the handled 400, 405 and 406 answers do not.
 */
@Singleton
public class ErrorPages {

  private static final List<String[]> PRODUCIBLE =
      List.of(new String[] {"text", "html"}, new String[] {"application", "json"});

  private static final Map<Integer, String> REASONS = new LinkedHashMap<>();

  static {
    REASONS.put(400, "Bad Request");
    REASONS.put(401, "Unauthorized");
    REASONS.put(403, "Forbidden");
    REASONS.put(404, "Not Found");
    REASONS.put(405, "Method Not Allowed");
    REASONS.put(406, "Not Acceptable");
    REASONS.put(415, "Unsupported Media Type");
    REASONS.put(422, "Unprocessable Entity");
    REASONS.put(500, "Internal Server Error");
    REASONS.put(503, "Service Unavailable");
  }

  private static final String WHITELABEL_PREFIX =
      "<html><body><h1>Whitelabel Error Page</h1>"
          + "<p>This application has no explicit mapping for /error, "
          + "so you are seeing this as a fallback.</p><div id='created'>";

  private final Clock clock;
  private final ObjectMapper objectMapper;

  public ErrorPages(ObjectMapper objectMapper) {
    this.clock = Clock.systemUTC();
    this.objectMapper = objectMapper;
  }

  /** The error page answer for a request whose handler failed with the given status. */
  MutableHttpResponse<?> errorPage(ApiRequest request, int status, String rawPath) {
    return errorPage(request, status, rawPath, reason(status));
  }

  MutableHttpResponse<?> errorPage(ApiRequest request, int status, String rawPath, String reason) {
    return errorPage(request, HttpStatus.valueOf(status), status, reason, rawPath);
  }

  private MutableHttpResponse<?> errorPage(
      ApiRequest request, HttpStatus responseStatus, int status, String reason, String rawPath) {
    List<Negotiator.MediaType> accepted;
    try {
      accepted = Negotiator.parseAccept(request.header("Accept"));
    } catch (Negotiator.ParseException e) {
      return Responses.empty(responseStatus);
    }
    if (acceptsHtml(accepted)) {
      return whitelabel(responseStatus, status, reason);
    }
    Negotiator.MediaType selected;
    try {
      selected = Negotiator.selectJson(accepted);
    } catch (Negotiator.ParseException e) {
      return Responses.empty(responseStatus);
    }
    if (!Negotiator.writableJson(selected)) {
      return Responses.empty(responseStatus);
    }
    return document(responseStatus, status, reason, rawPath, selected);
  }

  /** What the original answered for a request to /error that never had an error to describe. */
  MutableHttpResponse<?> directErrorRequest(ApiRequest request) {
    return errorPage(request, HttpStatus.INTERNAL_SERVER_ERROR, 999, "None", null);
  }

  private MutableHttpResponse<?> whitelabel(HttpStatus responseStatus, int status, String reason) {
    String date =
        DateTimeFormatter.ofPattern("EEE MMM dd HH:mm:ss zzz yyyy", Locale.ENGLISH)
            .withZone(java.time.ZoneId.of("UTC"))
            .format(ZonedDateTime.now(clock));
    String html =
        WHITELABEL_PREFIX
            + date
            + "</div><div>There was an unexpected error (type="
            + reason
            + ", status="
            + status
            + ").</div></body></html>";
    return Responses.body(responseStatus, html.getBytes(), "text/html;charset=UTF-8");
  }

  private MutableHttpResponse<?> document(
      HttpStatus responseStatus,
      int status,
      String reason,
      String rawPath,
      Negotiator.MediaType selected) {
    Map<String, Object> body = new LinkedHashMap<>();
    body.put("timestamp", timestamp());
    body.put("status", status);
    body.put("error", reason);
    if (rawPath != null) {
      body.put("path", rawPath);
    }
    byte[] json = Json.serialize(objectMapper, body);
    if (selected != null && selected.charset() != null) {
      json = new String(json, java.nio.charset.StandardCharsets.UTF_8).getBytes(selected.charset());
    }
    return Responses.body(
        responseStatus, json, selected == null ? "application/json" : selected.toString());
  }

  private String timestamp() {
    return DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS")
            .withZone(ZoneOffset.UTC)
            .format(ZonedDateTime.now(clock))
        + "+00:00";
  }

  /**
   * True when the request asked for the original's HTML error page, which it wrote whenever the
   * accepted types named text html or a text subtype that could stand for it, whatever their
   * quality, but never through a plain wildcard type.
   */
  private boolean acceptsHtml(List<Negotiator.MediaType> accepted) {
    for (Negotiator.MediaType mediaType : accepted) {
      if (mediaType.type.equals("text")
          && (mediaType.subtype.equals("html") || mediaType.isWildcardSubtype())) {
        return true;
      }
    }
    return false;
  }

  static String reason(int status) {
    String reason = REASONS.get(status);
    return reason == null ? "" : reason;
  }
}
