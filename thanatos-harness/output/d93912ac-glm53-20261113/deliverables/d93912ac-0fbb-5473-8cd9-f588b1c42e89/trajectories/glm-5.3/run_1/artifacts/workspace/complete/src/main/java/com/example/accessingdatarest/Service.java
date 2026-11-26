package com.example.accessingdatarest;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;

import io.vertx.core.buffer.Buffer;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;

/**
 * Every endpoint of the original service, producing byte-identical responses: the entry
 * point, the people collection and its items, the searches, the profile documents and the
 * behaviour for requests the original service does not implement.
 */
@ApplicationScoped
public class Service {

    static final List<Media.Type> HAL_PRODUCIBLE = Media.REPOSITORY_PRODUCIBLE;

    static final List<Media.Type> ALPS_PRODUCIBLE = List.of(Media.ALPS_JSON);

    static final List<Media.Type> PROFILE_PRODUCIBLE = Media.PROFILE_PRODUCIBLE;

    static final List<Media.Type> ALPS_STRING_PRODUCIBLE = Media.ALPS_STRING_PRODUCIBLE;

    static final List<Media.Type> ERROR_PRODUCIBLE = Media.ERROR_PRODUCIBLE;

    static final java.util.Set<String> COMPACT_PROFILE_TYPES = java.util.Set.of(
            "application/schema+json",
            "application/json-patch+json",
            "application/merge-patch+json",
            "application/x-spring-data-verbose+json",
            "application/x-spring-data-compact+json",
            "application/vnd.api+json");

    private static final Pattern ID = Pattern.compile("^/people/([^/]+)$");
    private static final Pattern PROPERTY = Pattern.compile("^/people/([^/]+)/([^/]+)$");
    private static final Pattern SEARCH = Pattern.compile("^/people/search/([^/]+)$");

    private static final Pattern PROFILE_CHILD = Pattern.compile("^/profile/([^/]+)$");

    private final Documents documents = new Documents();
    private final ObjectMapper mapper = new ObjectMapper();

    @jakarta.inject.Inject
    PersonRepository people;

    /** Applies an endpoint to a request the dispatcher has already parsed. */
    void serve(RoutingContext ctx, List<Media.Type> accept) {
        String path = routePath(ctx);
        String method = ctx.request().method().name();

        if (path.equals("/")) {
            root(ctx, accept, method);
        } else if (path.equals("/profile")) {
            profileIndex(ctx, accept, method);
        } else if (path.equals("/profile/people")) {
            alps(ctx, accept, method);
        } else if (profileChild(path)) {
            profileUnknown(ctx, accept, method);
        } else if (path.equals("/people")) {
            collection(ctx, accept, method);
        } else {
            Matcher search = SEARCH.matcher(path);
            Matcher item = ID.matcher(path);
            Matcher property = PROPERTY.matcher(path);
            if (path.equals("/people/search") && (method.equals("PUT") || method.equals("PATCH")
                    || method.equals("DELETE"))) {
                // a write to the search listing address reaches the item handler, whose
                // identifier conversion then fails the way the original service reports it
                item(ctx, accept, method, "search");
            } else if (path.equals("/people/search")) {
                searchListing(ctx, accept, method);
            } else if (search.matches()) {
                searchExecute(ctx, accept, method, search.group(1));
            } else if (startsWith(path, "/people/search/") && slashes(path) == 4) {
                // the original service's search handler also matches a path one segment
                // deeper, and answers an unknown search the same way there
                searchExecute(ctx, accept, method, null);
            } else if (startsWith(path, "/people/") && slashes(path) == 4) {
                // the original service's item property handler matches a path one segment
                // deeper, and finds nothing to look at
                nestedUnknown(ctx, accept, method);
            } else if (item.matches()) {
                item(ctx, accept, method, item.group(1));
            } else if (property.matches()) {
                property(ctx, accept, method, property.group(1), property.group(2));
            } else {
                unknown(ctx, accept, 404, Errors.REASONS_404);
            }
        }
    }

    /**
     * The path a request routes by: the original service drops the path parameters each
     * segment carries after a semicolon, everywhere except in the addresses its documents
     * report.
     */
    static String routePath(RoutingContext ctx) {
        String path = pathOf(ctx);
        if (!path.contains(";")) {
            return path;
        }
        StringBuilder routed = new StringBuilder();
        for (String segment : path.split("/", -1)) {
            routed.append('/');
            int cut = segment.indexOf(';');
            routed.append(cut == -1 ? segment : segment.substring(0, cut));
        }
        return routed.substring(1);
    }

    /** True for the path of an unknown profile document, one name under the index. */
    private static boolean profileChild(String path) {
        Matcher matcher = PROFILE_CHILD.matcher(path);
        return matcher.matches() && !matcher.group(1).isEmpty()
                && !matcher.group(1).contains("/");
    }

    /** The number of slashes of a path. */
    private static int slashes(String path) {
        int count = 0;
        for (char c : path.toCharArray()) {
            if (c == '/') {
                count++;
            }
        }
        return count;
    }

    private static boolean startsWith(String path, String prefix) {
        return path.startsWith(prefix);
    }

    /**
     * A path one segment deeper than the handlers the original service registers: the
     * reading methods reach a lookup that finds nothing, and the writing ones nothing
     * to write to.
     */
    private void nestedUnknown(RoutingContext ctx, List<Media.Type> accept, String method) {
        switch (method) {
            case "GET", "HEAD", "DELETE" -> {
                Web.begin(ctx);
                Web.sendEmpty(ctx, 404);
            }
            default -> unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    // ------------------------------------------------------------------ entry point

    private void root(RoutingContext ctx, List<Media.Type> accept, String method) {
        if (method.equals("GET")) {
            Web.begin(ctx);
            Web.disposition(ctx);
            writeHal(ctx, accept, 200, Documents.index(Web.baseUri(ctx)));
        } else if (method.equals("HEAD")) {
            Web.begin(ctx);
            Web.sendHeadOnly(ctx, 204);
        } else if (method.equals("OPTIONS")) {
            Web.begin(ctx);
            Web.allow(ctx, "GET");
            Web.sendEmpty(ctx, 200);
        } else {
            unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    // ------------------------------------------------------------------ collection

    private void collection(RoutingContext ctx, List<Media.Type> accept, String method) {
        switch (method) {
            case "GET" -> {
                Requests.Pageable pageable = Requests.pageable(ctx);
                PersonRepository.PageOf page = people.page(pageable.number(), pageable.size(), pageable.orders());
                Documents.Page meta = new Documents.Page(pageable.number(), pageable.size(),
                        page.totalElements(), totalPages(page.totalElements(), pageable.size()));
                Web.begin(ctx);
                Web.disposition(ctx);
                writeHal(ctx, accept, 200, Documents.collection(Web.baseUri(ctx), page.items(), meta,
                        number -> Requests.pageLink(ctx, pageable, number), selfLink(ctx, pageable), true));
            }
            case "HEAD" -> {
                Web.begin(ctx);
                Web.link(ctx, Web.baseUri(ctx) + "/people", Web.baseUri(ctx) + "/profile/people",
                        Web.baseUri(ctx) + "/people/search");
                Web.sendHeadOnly(ctx, 204);
            }
            case "POST" -> {
                createPerson(ctx, accept);
            }
            case "OPTIONS" -> {
                Web.begin(ctx);
                Web.allow(ctx, "HEAD,POST,GET,OPTIONS");
                Web.sendEmpty(ctx, 200);
            }
            default -> unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    /**
     * True when both names fit their columns, and otherwise the original service's own
     * complaint about the first column that does not, in the statement a write carries.
     */
    private boolean fitsColumns(String firstName, String lastName, boolean insert, RoutingContext ctx,
            List<Media.Type> accept) {
        String sql = insert ? INSERT_STATEMENT : UPDATE_STATEMENT;
        if (firstName != null && firstName.length() > 255) {
            writeFailure(ctx, accept, 409, 500, Errors.valueTooLong("FIRST_NAME", firstName, sql));
            return false;
        }
        if (lastName != null && lastName.length() > 255) {
            writeFailure(ctx, accept, 409, 500, Errors.valueTooLong("LAST_NAME", lastName, sql));
            return false;
        }
        return true;
    }

    private void createPerson(RoutingContext ctx, List<Media.Type> accept) {
        JsonNode body = readCreateBody(ctx);
        if (body == null) {
            return;
        }
        boolean hasAccept = Requests.hasAccept(ctx);
        String firstName = body.path("firstName").asText(null);
        String lastName = body.path("lastName").asText(null);
        if (!fitsColumns(firstName, lastName, true, ctx, accept)) {
            return;
        }
        Person created = people.create(firstName, lastName);
        Web.begin(ctx);
        Web.disposition(ctx);
        if (!producible(ctx, accept)) {
            return;
        }
        Web.location(ctx, Web.baseUri(ctx) + "/people/" + created.getId());
        if (hasAccept) {
            writeHal(ctx, accept, 201, Documents.item(Web.baseUri(ctx), created, true));
        } else {
            Web.sendEmpty(ctx, 201);
        }
    }

    /**
     * True when the request's acceptable types can carry an entity response: a write
     * against an unacceptable type still applies, and the original service reports it as
     * a 406 naming its default type.
     */
    private boolean producible(RoutingContext ctx, List<Media.Type> accept) {
        Object selected = Negotiation.select(accept, HAL_PRODUCIBLE);
        if (selected instanceof Negotiation.Selected) {
            return true;
        }
        ctx.response().putHeader("Accept", Media.HAL_JSON.toString());
        Web.sendEmpty(ctx, 406);
        return false;
    }

    // ------------------------------------------------------------------ item

    private void item(RoutingContext ctx, List<Media.Type> accept, String method, String idText) {
        Long id = parseId(idText);
        if (id == null) {
            String text = decoded(idText);
            writeFailure(ctx, accept, 500, Errors.nestedCause("For input string: \"" + text.trim() + "\"",
                    "Failed to convert from type [java.lang.String] to type [java.lang.Long] for value ["
                            + reported(text) + "]"));
            return;
        }
        switch (method) {
            case "GET" -> {
                Person person = people.byId(id);
                if (person == null) {
                    notFound(ctx, accept);
                } else {
                    Web.begin(ctx);
                    Web.disposition(ctx);
                    writeHal(ctx, accept, 200, Documents.item(Web.baseUri(ctx), person, false));
                }
            }
            case "HEAD" -> {
                Person person = people.byId(id);
                if (person == null) {
                    Web.begin(ctx);
                    Web.sendHeadOnly(ctx, 404);
                } else {
                    Web.begin(ctx);
                    Web.itemLink(ctx, Web.baseUri(ctx) + "/people/" + id);
                    Web.sendHeadOnly(ctx, 204);
                }
            }
            case "PUT" -> replace(ctx, accept, id, idText, false);
            case "PATCH" -> replace(ctx, accept, id, idText, true);
            case "DELETE" -> {
                Person person = people.byId(id);
                if (person == null) {
                    Web.begin(ctx);
                    Web.sendEmpty(ctx, 404);
                } else {
                    people.remove(id);
                    boolean hasAccept = Requests.hasAccept(ctx);
                    Web.begin(ctx);
                    Web.disposition(ctx);
                    if (!producible(ctx, accept)) {
                        return;
                    }
                    if (hasAccept) {
                        writeHal(ctx, accept, 200, Documents.item(Web.baseUri(ctx), person, true));
                    } else {
                        Web.sendEmpty(ctx, 204);
                    }
                }
            }
            case "OPTIONS" -> {
                Web.begin(ctx);
                Web.allow(ctx, "HEAD,DELETE,GET,OPTIONS,PUT,PATCH");
                Web.acceptPatch(ctx);
                Web.sendEmpty(ctx, 200);
            }
            default -> unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    private void replace(RoutingContext ctx, List<Media.Type> accept, long id, String idText, boolean patch) {
        if (patch) {
            // a patch refuses a type it cannot read before it looks the row up
            if (!contentTypeAccepted(ctx)) {
                return;
            }
            if (people.byId(id) == null) {
                Web.begin(ctx);
                Web.sendEmpty(ctx, 404);
                return;
            }
            JsonNode body = readItemBody(ctx, true, true);
            if (body == null) {
                return;
            }
            Person patched = people.byId(id);
            if (body.has("firstName")) {
                patched.setFirstName(body.path("firstName").asText(null));
            }
            if (body.has("lastName")) {
                patched.setLastName(body.path("lastName").asText(null));
            }
            if (!fitsColumns(patched.getFirstName(), patched.getLastName(), false, ctx, accept)) {
                return;
            }
            respondItem(ctx, accept, people.save(patched));
            return;
        }
        // a replacement reads the document before it looks the row up
        JsonNode body = readItemBody(ctx, false, people.byId(id) != null);
        if (body == null) {
            return;
        }
        Person existing = people.byId(id);
        if (existing == null) {
            String message = "Row was updated or deleted by another transaction"
                    + " (or unsaved-value mapping was incorrect):"
                    + " [com.example.accessingdatarest.Person#" + id + "]";
            writeFailure(ctx, accept, 409, 500, Errors.nestedCause(message, message));
            return;
        }
        existing.setFirstName(body.path("firstName").asText(null));
        existing.setLastName(body.path("lastName").asText(null));
        if (!fitsColumns(existing.getFirstName(), existing.getLastName(), false, ctx, accept)) {
            return;
        }
        Person saved = people.save(existing);
        Web.begin(ctx);
        Web.disposition(ctx);
        if (!producible(ctx, accept)) {
            return;
        }
        Web.location(ctx, Web.baseUri(ctx) + "/people/" + saved.getId());
        if (Requests.hasAccept(ctx)) {
            writeHal(ctx, accept, 200, Documents.item(Web.baseUri(ctx), saved, true));
        } else {
            Web.sendEmpty(ctx, 204);
        }
    }

    /** Answers a write with the entity the original service returns for it. */
    private void respondItem(RoutingContext ctx, List<Media.Type> accept, Person saved) {
        Web.begin(ctx);
        Web.disposition(ctx);
        if (!producible(ctx, accept)) {
            return;
        }
        if (Requests.hasAccept(ctx)) {
            writeHal(ctx, accept, 200, Documents.item(Web.baseUri(ctx), saved, true));
        } else {
            Web.sendEmpty(ctx, 204);
        }
    }

    // ------------------------------------------------------------------ properties

    private void property(RoutingContext ctx, List<Media.Type> accept, String method, String idText,
            String property) {
        switch (method) {
            case "GET", "HEAD", "DELETE" -> {
                Web.begin(ctx);
                Web.sendEmpty(ctx, 404);
            }
            case "PUT", "PATCH", "POST" -> updateProperty(ctx, accept);
            case "OPTIONS" -> unknown(ctx, accept, 404, Errors.REASONS_404);
            default -> unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    /**
     * A write against a property path: the original service reads the body as a collection
     * model, so a body it cannot read is refused, and one it can leaves nothing to write.
     */
    private void updateProperty(RoutingContext ctx, List<Media.Type> accept) {
        if (readPropertyBody(ctx) == null) {
            return;
        }
        Web.begin(ctx);
        Web.sendEmpty(ctx, 404);
    }

    /**
     * The complaint the original service's reader reports for a document of the wrong
     * shape for the type it reads, or null when the shape is one it accepts.
     */
    private Buffer shapeComplaint(RoutingContext ctx, JsonNode body, String model, boolean arrayTyped) {
        byte[] bytes = bytesOf(ctx);
        try (com.fasterxml.jackson.core.JsonParser parser = mapper.getFactory().createParser(bytes)) {
            com.fasterxml.jackson.core.JsonToken token = parser.nextToken();
            if (token == null) {
                // the original service reports no document at all as a parser complaint
                return shapeComplaint(NO_CONTENT, NO_CONTENT_LOCATION);
            }
            // the original service reports where the offending token starts
            int line = parser.currentTokenLocation().getLineNr();
            int column = parser.currentTokenLocation().getColumnNr();
            String location = "\n at [Source: REDACTED (`StreamReadFeature.INCLUDE_SOURCE_IN_LOCATION`"
                    + " disabled); line: " + line + ", column: " + column + "]";
            switch (token) {
                case VALUE_STRING:
                    return shapeComplaint("Cannot construct instance of `" + model
                            + "` (although at least one Creator exists): no String-argument"
                            + " constructor/factory method to deserialize from String value ('"
                            + parser.getText() + "')", location);
                case VALUE_NUMBER_INT:
                    return shapeComplaint("Cannot construct instance of `" + model
                            + "` (although at least one Creator exists): no int/Int-argument"
                            + " constructor/factory method to deserialize from Number value ("
                            + parser.getNumberValue() + ")", location);
                case VALUE_NUMBER_FLOAT:
                    return shapeComplaint("Cannot construct instance of `" + model
                            + "` (although at least one Creator exists): no double/Double-argument"
                            + " constructor/factory method to deserialize from Number value ("
                            + parser.getNumberValue() + ")", location);
                case VALUE_TRUE:
                case VALUE_FALSE:
                    return shapeComplaint("Cannot construct instance of `" + model
                            + "` (although at least one Creator exists): no boolean/Boolean-argument"
                            + " constructor/factory method to deserialize from boolean value ("
                            + parser.getBooleanValue() + ")", location);
                case START_ARRAY:
                    String typed = arrayTyped ? model + "<java.lang.Object>" : model;
                    return shapeComplaint("Cannot deserialize value of type `" + typed
                            + "` from Array value (token `JsonToken.START_ARRAY`)", location);
                default:
                    return null;
            }
        } catch (Exception ex) {
            parseError = ex.getMessage();
            return parseErrorBody();
        }
    }

    /** The complaint of the original service's parser for a body without a document. */
    private static final String NO_CONTENT = "No content to map due to end-of-input";

    private static final String NO_CONTENT_LOCATION = "\n"
            + " at [Source: REDACTED (`StreamReadFeature.INCLUDE_SOURCE_IN_LOCATION` disabled); line: 1]";

    /**
     * The two-level complaint of the original service's reader for a wrong shape: the
     * location of the offending token belongs to the inner level only.
     */
    /**
     * The complaint the original's reader raises when a name arrives as a collection: a
     * create reports where the collection starts, an item write only that it failed.
     */
    private Buffer nameComplaint(RoutingContext ctx, boolean item, boolean patch) {
        try (com.fasterxml.jackson.core.JsonParser parser = mapper.getFactory()
                .createParser(bytesOf(ctx))) {
            if (parser.nextToken() != com.fasterxml.jackson.core.JsonToken.START_OBJECT) {
                return null;
            }
            while (parser.nextToken() == com.fasterxml.jackson.core.JsonToken.FIELD_NAME) {
                String field = parser.currentName();
                com.fasterxml.jackson.core.JsonToken value = parser.nextToken();
                if ((field.equals("firstName") || field.equals("lastName"))
                        && (value == com.fasterxml.jackson.core.JsonToken.START_ARRAY
                                || value == com.fasterxml.jackson.core.JsonToken.START_OBJECT)) {
                    return collectionComplaint(field, value, parser, item, patch);
                }
                parser.skipChildren();
            }
        } catch (Exception ex) {
            return null;
        }
        return null;
    }

    /** The complaint itself, in the form the path that reads it reports it in. */
    private Buffer collectionComplaint(String field, com.fasterxml.jackson.core.JsonToken value,
            com.fasterxml.jackson.core.JsonParser parser, boolean item, boolean patch) {
        String complaint = "Cannot deserialize value of type `java.lang.String` from "
                + (value == com.fasterxml.jackson.core.JsonToken.START_ARRAY ? "Array" : "Object")
                + " value (token `JsonToken." + value + "`)";
        if (!item) {
            int line = parser.currentTokenLocation().getLineNr();
            int column = parser.currentTokenLocation().getColumnNr();
            return Errors.nestedCause(complaint
                    + "\n at [Source: REDACTED (`StreamReadFeature.INCLUDE_SOURCE_IN_LOCATION` disabled);"
                    + " line: " + line + ", column: " + column + "]"
                    + " (through reference chain: com.example.accessingdatarest.Person[\"" + field + "\"])",
                    "JSON parse error: " + complaint);
        }
        return Errors.nestedCause(complaint + "\n at [Source: UNKNOWN; byte offset: #UNKNOWN]"
                + " (through reference chain: com.example.accessingdatarest.Person[\"" + field + "\"])",
                patch ? "Could not read payload"
                        : "Could not read an object of type class com.example.accessingdatarest.Person"
                                + " from the request");
    }

    private Buffer shapeComplaint(String message, String location) {
        return Errors.nestedCause(message + location, "JSON parse error: " + message);
    }

    /** The bytes of a request's body, or none when the request carries none. */
    private static byte[] bytesOf(RoutingContext ctx) {
        return ctx.body().buffer() == null ? new byte[0] : ctx.body().buffer().getBytes();
    }

    // ------------------------------------------------------------------ searches

    private void searchListing(RoutingContext ctx, List<Media.Type> accept, String method) {
        switch (method) {
            case "GET" -> {
                Web.begin(ctx);
                Web.disposition(ctx);
                writeHal(ctx, accept, 200,
                        Documents.searchList(Web.baseUri(ctx), Requests.queryOf(ctx)));
            }
            case "HEAD" -> {
                Web.begin(ctx);
                Web.sendHeadOnly(ctx, 204);
            }
            case "OPTIONS" -> {
                Web.begin(ctx);
                Web.allow(ctx, "GET");
                Web.sendEmpty(ctx, 200);
            }
            default -> unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    /**
     * Runs a search: the one search the original service exposes, or the empty answer an
     * unknown search name receives for every method.
     */
    private void searchExecute(RoutingContext ctx, List<Media.Type> accept, String method, String search) {
        if (search == null || !search.equals("findByLastName")) {
            switch (method) {
                case "GET", "PUT", "POST", "PATCH", "DELETE" -> {
                    Web.begin(ctx);
                    Web.sendEmpty(ctx, 404);
                }
                case "HEAD" -> {
                    Web.begin(ctx);
                    Web.sendHeadOnly(ctx, 404);
                }
                case "OPTIONS" -> {
                    Web.begin(ctx);
                    Web.allow(ctx, "GET, HEAD, POST, PUT, DELETE, OPTIONS, PATCH");
                    Web.sendEmpty(ctx, 404);
                }
                // a method the original service does not implement reaches no handler
                default -> unknown(ctx, accept, 404, Errors.REASONS_404);
            }
            return;
        }
        switch (method) {
            case "GET" -> {
                String name = Requests.searchParam(ctx, "name");
                List<Person> found = people.byLastName(name);
                Web.begin(ctx);
                Web.disposition(ctx);
                writeHal(ctx, accept, 200,
                        Documents.searchResult(Web.baseUri(ctx), found, Requests.selfHref(ctx)));
            }
            case "HEAD" -> {
                Web.begin(ctx);
                Web.sendHeadOnly(ctx, 204);
            }
            case "OPTIONS" -> {
                Web.begin(ctx);
                Web.allow(ctx, "GET");
                Web.sendEmpty(ctx, 200);
            }
            case "PUT", "PATCH", "POST", "DELETE" -> notFound(ctx, accept);
            default -> unknown(ctx, accept, 404, Errors.REASONS_404);
        }
    }

    // ------------------------------------------------------------------ profile

    private void profileIndex(RoutingContext ctx, List<Media.Type> accept, String method) {
        switch (method) {
            case "GET" -> {
                Web.begin(ctx);
                Web.disposition(ctx);
                Object selected = Negotiation.select(accept, PROFILE_PRODUCIBLE, Service::renderable);
                if (selected instanceof Negotiation.Selected chosen && compactProfile(chosen.type())) {
                    // the profile types the original service renders as a list of relations
                    Web.sendBody(ctx, 200, chosen.type().toString(),
                            Web.encode(documents.toBytes(Documents.profileIndexList(Web.baseUri(ctx))),
                                    chosen.type()));
                } else if (selected instanceof Negotiation.NotRenderable) {
                    notRenderable(ctx, accept);
                } else if (selected instanceof Negotiation.Selected) {
                    writeProducible(ctx, accept, 200, Documents.profileIndex(Web.baseUri(ctx)),
                            PROFILE_PRODUCIBLE);
                } else {
                    notAcceptable(ctx, accept, PROFILE_PRODUCIBLE);
                }
            }
            case "HEAD" -> {
                Web.begin(ctx);
                writeHeadRenderable(ctx, accept, 200, PROFILE_PRODUCIBLE);
            }
            case "OPTIONS" -> {
                Web.begin(ctx);
                Web.allow(ctx, "GET");
                Web.sendEmpty(ctx, 200);
            }
            case "POST", "PUT", "PATCH", "DELETE", "TRACE" -> methodNotAllowed(ctx, accept, "GET, OPTIONS");
            default -> methodNotAllowed(ctx, accept, "GET, OPTIONS");
        }
    }

    private void alps(RoutingContext ctx, List<Media.Type> accept, String method) {
        switch (method) {
            case "GET" -> {
                Web.begin(ctx);
                Web.disposition(ctx);
                writeStringProducible(ctx, accept, 200, Buffer.buffer(Alps.person(Web.baseUri(ctx))),
                        ALPS_STRING_PRODUCIBLE);
            }
            case "HEAD" -> {
                Web.begin(ctx);
                writeHeadProducible(ctx, accept, 200, ALPS_STRING_PRODUCIBLE, true);
            }
            case "OPTIONS" -> alpsOptions(ctx, accept);
            case "POST", "PUT", "PATCH", "DELETE" -> methodNotAllowed(ctx, accept, "GET, OPTIONS");
            default -> methodNotAllowed(ctx, accept, "GET, OPTIONS");
        }
    }

    /**
     * True for the profile types the original service renders as a list of relations
     * rather than a map of them.
     */
    private static boolean compactProfile(Media.Type type) {
        return COMPACT_PROFILE_TYPES.contains(type.toString());
    }

    /** Answers an OPTIONS request the way the profile documents' handler does. */
    private void alpsOptions(RoutingContext ctx, List<Media.Type> accept) {
        Web.beginPlain(ctx);
        Object selected = Negotiation.select(effectiveAccept(accept), ALPS_PRODUCIBLE);
        if (selected instanceof Negotiation.Selected) {
            Web.begin(ctx);
            Web.allow(ctx, "GET");
            Web.sendEmpty(ctx, 200);
        } else {
            notAcceptable(ctx, accept, ALPS_PRODUCIBLE, false);
        }
    }

    /**
     * The acceptable types an OPTIONS request negotiates with: the wildcard type is
     * dropped and the default type is appended, the way the original service's handler
     * mapping does.
     */
    private List<Media.Type> effectiveAccept(List<Media.Type> accept) {
        return Negotiation.effectiveAccept(accept, Media.HAL_JSON);
    }

    /**
     * Writes a plain string the original service's string converter answers: every concrete
     * acceptable type echoes itself, so the negotiation decides the content type.
     */
    private void writeStringProducible(RoutingContext ctx, List<Media.Type> accept, int status, Buffer body,
            List<Media.Type> producible) {
        Object selected = Negotiation.select(accept, producible);
        if (selected instanceof Negotiation.Selected chosen) {
            Buffer encoded = Web.encode(body.getBytes(), chosen.type());
            if (encoded == null) {
                writeError(ctx, accept, 500, Errors.REASONS_500);
                return;
            }
            Web.sendBody(ctx, status, chosen.type().toString(), encoded);
        } else if (selected instanceof Negotiation.NotWritable) {
            writeError(ctx, accept, 500, Errors.REASONS_500);
        } else {
            notAcceptable(ctx, accept, ALPS_STRING_PRODUCIBLE);
        }
    }

    /**
     * An unknown profile path: the original service fails to resolve its model and
     * reports the failure, and answers an unknown method like the paths it knows.
     */
    private void profileUnknown(RoutingContext ctx, List<Media.Type> accept, String method) {
        if (method.equals("GET") || method.equals("HEAD")) {
            writeError(ctx, accept, 500, Errors.REASONS_500);
            return;
        }
        if (method.equals("OPTIONS")) {
            // an OPTIONS request answers like the profile documents' own handler
            alpsOptions(ctx, accept);
            return;
        }
        methodNotAllowed(ctx, accept, "GET, OPTIONS");
    }

    // ------------------------------------------------------------------ shared writing

    /** Writes a HAL document, negotiating the way the original service does. */
    private void writeHal(RoutingContext ctx, List<Media.Type> accept, int status, Map<String, Object> document) {
        writeProducible(ctx, accept, status, document, HAL_PRODUCIBLE);
    }

    private void writeProducible(RoutingContext ctx, List<Media.Type> accept, int status,
            Map<String, Object> document, List<Media.Type> producible) {
        Object selected = Negotiation.select(accept, producible, Service::renderable);
        if (selected instanceof Negotiation.Selected chosen) {
            Buffer body = Web.encode(documents.toBytes(document), chosen.type());
            if (body == null) {
                writeError(ctx, accept, 500, Errors.REASONS_500);
                return;
            }
            Web.sendBody(ctx, status, chosen.type().toString(), body);
        } else if (selected instanceof Negotiation.NotRenderable) {
            // the original service has no renderer for the type the request names and
            // reports the two it can write the document as
            notRenderable(ctx, accept);
        } else if (selected instanceof Negotiation.NotWritable) {
            writeError(ctx, accept, 500, Errors.REASONS_500);
        } else if (producible == HAL_PRODUCIBLE) {
            notAcceptableEntity(ctx, accept);
        } else {
            notAcceptable(ctx, accept, producible);
        }
    }

    /** True for the types the original service can render a document as. */
    private static boolean renderable(Media.Type type) {
        // the original service exposes the forms type in negotiation but has no renderer
        // for it on the collection and profile documents
        return !("application".equals(type.type()) && "prs.hal-forms+json".equals(type.subtype()));
    }

    /** The 406 for a type the original service cannot render: the two it can. */
    private void notRenderable(RoutingContext ctx, List<Media.Type> accept) {
        ctx.response().putHeader("Accept", "application/hal+json, application/json");
        writeError(ctx, accept, 406, Errors.REASONS_406);
    }

    private void writeHeadProducible(RoutingContext ctx, List<Media.Type> accept, int status,
            List<Media.Type> producible) {
        writeHeadProducible(ctx, accept, status, producible, false);
    }

    /**
     * The HEAD answer of an endpoint whose document names a content type even without a
     * body: the profile endpoints report the type their GET would write.
     */
    private void writeHeadProducible(RoutingContext ctx, List<Media.Type> accept, int status,
            List<Media.Type> producible, boolean contentType) {
        Object selected = Negotiation.select(accept, producible);
        if (selected instanceof Negotiation.Selected chosen) {
            if (contentType) {
                ctx.response().putHeader("Content-Type", chosen.type().toString());
            }
            Web.sendHeadOnly(ctx, status);
        } else if (selected instanceof Negotiation.NotWritable) {
            writeError(ctx, accept, 500, Errors.REASONS_500);
        } else if (producible == HAL_PRODUCIBLE) {
            notAcceptableEntity(ctx, accept);
        } else {
            notAcceptable(ctx, accept, producible);
        }
    }

    /**
     * The HEAD answer of an endpoint that names no type without a body but refuses a
     * type it has no renderer for, the way the profile documents do.
     */
    private void writeHeadRenderable(RoutingContext ctx, List<Media.Type> accept, int status,
            List<Media.Type> producible) {
        Object selected = Negotiation.select(accept, producible, Service::renderable);
        if (selected instanceof Negotiation.Selected chosen) {
            ctx.response().putHeader("Content-Type", chosen.type().toString());
            Web.sendHeadOnly(ctx, status);
        } else if (selected instanceof Negotiation.NotRenderable) {
            notRenderable(ctx, accept);
        } else if (selected instanceof Negotiation.NotWritable) {
            writeError(ctx, accept, 500, Errors.REASONS_500);
        } else {
            notAcceptable(ctx, accept, producible);
        }
    }

    /** The 406 response: the producible types, and an error body when one can be written. */
    private void notAcceptable(RoutingContext ctx, List<Media.Type> accept, List<Media.Type> producible) {
        notAcceptable(ctx, accept, producible, true);
    }

    /**
     * The 406 response: the producible types, and an error body when one can be written.
     * The requests the original service refuses in its handler mapping carry no "Vary".
     */
    private void notAcceptable(RoutingContext ctx, List<Media.Type> accept, List<Media.Type> producible,
            boolean vary) {
        ctx.response().putHeader("Accept", Negotiation.notAcceptableHeader(producible));
        if (vary) {
            writeError(ctx, accept, 406, Errors.REASONS_406);
        } else {
            writeErrorBody(ctx, accept, 406, Errors.REASONS_406);
        }
    }

    /**
     * The 406 response of a repository endpoint: the original service names only its
     * default type, not the full set it can produce.
     */
    private void notAcceptableEntity(RoutingContext ctx, List<Media.Type> accept) {
        ctx.response().putHeader("Accept", Media.HAL_JSON.toString());
        writeError(ctx, accept, 406, Errors.REASONS_406);
    }

    /**
     * Writes the plain error document the original service writes when its own layer
     * fails before any endpoint adds its headers.
     */
    private void writePlainError(RoutingContext ctx, List<Media.Type> accept, int status, String reason) {
        Web.beginPlain(ctx);
        writeErrorBody(ctx, accept, status, reason);
    }

    /**
     * A failure inside a handler: the original service reports it as an error document
     * with the given status.
     */
    private void writeFailure(RoutingContext ctx, List<Media.Type> accept, int status, Buffer body) {
        writeFailure(ctx, accept, status, status, body);
    }

    /**
     * Writes an error document, or, when the request accepts none of the types the document
     * comes in, the status the original's own error dispatch reaches instead: a read
     * complaint keeps its status, a failure the original raises while saving gives a 500.
     */
    private void writeFailure(RoutingContext ctx, List<Media.Type> accept, int status, int unwritable,
            Buffer body) {
        Web.begin(ctx);
        Web.disposition(ctx);
        if (Negotiation.htmlCompatible(accept)) {
            Web.sendWhitelabel(ctx, unwritable, Errors.whitelabel(ctx, unwritable, reasonOf(unwritable)));
            return;
        }
        Object selected = Negotiation.select(accept, ERROR_PRODUCIBLE);
        if (selected instanceof Negotiation.Selected chosen) {
            Buffer encoded = Web.encode(body.getBytes(), chosen.type());
            if (encoded == null) {
                Web.sendEmpty(ctx, unwritable);
                return;
            }
            Web.sendBody(ctx, status, chosen.type().toString(), encoded);
            return;
        }
        Web.sendEmpty(ctx, unwritable);
    }

    /** The reason text the original service pairs with a status. */
    private static String reasonOf(int status) {
        return switch (status) {
            case 400 -> Errors.REASONS_400;
            case 409 -> Errors.REASONS_409;
            default -> Errors.REASONS_500;
        };
    }

    private void methodNotAllowed(RoutingContext ctx, List<Media.Type> accept, String allow) {
        Web.beginPlain(ctx);
        Web.allow(ctx, allow);
        if (Web.isHead(ctx)) {
            Web.sendHeadOnly(ctx, 405);
            return;
        }
        writeErrorBody(ctx, accept, 405, Errors.REASONS_405);
    }

    /** The 404 without a body: a repository lookup that found nothing. */
    private void notFound(RoutingContext ctx, List<Media.Type> accept) {
        Web.begin(ctx);
        if (Web.isHead(ctx)) {
            Web.sendHeadOnly(ctx, 404);
        } else {
            Web.sendEmpty(ctx, 404);
        }
    }

    /**
     * Writes the error responses of the original service's error controller: a JSON document
     * for JSON requests, the fallback page for HTML requests, an empty response otherwise.
     */
    private void writeError(RoutingContext ctx, List<Media.Type> accept, int status, String reason) {
        Web.begin(ctx);
        Web.disposition(ctx);
        if (Web.isHead(ctx)) {
            if (Negotiation.htmlCompatible(accept)) {
                // a HEAD request reports the fallback page's headers, without its body
                ctx.response().putHeader("Content-Type", "text/html;charset=UTF-8");
                ctx.response().putHeader("Content-Language", "en-US");
                Web.sendPage(ctx, status, Errors.whitelabel(ctx, status, reason));
                return;
            }
            Object selected = Negotiation.select(accept, ERROR_PRODUCIBLE);
            if (selected instanceof Negotiation.Selected chosen) {
                ctx.response().putHeader("Content-Type", chosen.type().toString());
            }
            Web.sendHeadOnly(ctx, status);
            return;
        }
        writeErrorBody(ctx, accept, status, reason);
    }

    private void writeErrorBody(RoutingContext ctx, List<Media.Type> accept, int status, String reason) {
        if (Negotiation.htmlCompatible(accept)) {
            // an OPTIONS request the original service cannot answer with a document
            // reports every method it answers overall
            if (ctx.request().method().name().equals("OPTIONS")) {
                Web.allow(ctx, Errors.allowAllWithTrace());
            }
            Web.sendWhitelabel(ctx, status, Errors.whitelabel(ctx, status, reason));
            return;
        }
        Object selected = Negotiation.select(accept, ERROR_PRODUCIBLE);
        if (selected instanceof Negotiation.Selected chosen) {
            Buffer encoded = Web.encode(Errors.json(ctx, status, reason).getBytes(), chosen.type());
            if (encoded == null) {
                if (ctx.request().method().name().equals("OPTIONS")) {
                    Web.allow(ctx, Errors.allowAllWithTrace());
                }
                Web.sendEmpty(ctx, status);
                return;
            }
            Web.sendBody(ctx, status, chosen.type().toString(), encoded);
            return;
        }
        if (ctx.request().method().name().equals("OPTIONS")) {
            Web.allow(ctx, Errors.allowAllWithTrace());
        }
        Web.sendEmpty(ctx, status);
    }

    /** An "unknown" path: the original service reports it with its error document. */
    private void unknown(RoutingContext ctx, List<Media.Type> accept, int status, String reason) {
        writeError(ctx, accept, status, reason);
    }

    // ------------------------------------------------------------------ helpers

    /**
     * Reads the identifier the way the original service does: hex for "0x" prefixes,
     * decimal otherwise, and a failure for anything else.
     */
    static Long parseId(String text) {
        String trimmed = decoded(text).trim();
        try {
            if (trimmed.regionMatches(true, 0, "0x", 0, 2)) {
                return Long.decode(trimmed);
            }
            return Long.valueOf(trimmed);
        } catch (NumberFormatException ex) {
            return null;
        }
    }

    /**
     * The text of one path segment as the original server reads it: each escape is
     * resolved once, with the bytes the request sent.
     */
    /**
     * The value the original service reports in a complaint: a long one is cut short, with
     * a marker saying so.
     */
    static String reported(String value) {
        if (value.length() <= 100) {
            return value;
        }
        return value.substring(0, 100) + " (truncated)...";
    }

    static String decoded(String text) {
        if (text.indexOf('%') == -1) {
            return text;
        }
        java.io.ByteArrayOutputStream out = new java.io.ByteArrayOutputStream();
        for (int i = 0; i < text.length(); i++) {
            char c = text.charAt(i);
            if (c == '%' && i + 2 < text.length()) {
                int high = Character.digit(text.charAt(i + 1), 16);
                int low = Character.digit(text.charAt(i + 2), 16);
                if (high >= 0 && low >= 0) {
                    out.write((high << 4) | low);
                    i += 2;
                    continue;
                }
            }
            byte[] plain = String.valueOf(c).getBytes(java.nio.charset.StandardCharsets.UTF_8);
            out.write(plain, 0, plain.length);
        }
        return new String(out.toByteArray(), java.nio.charset.StandardCharsets.UTF_8);
    }

    /**
     * Reads the document a create carries, answering the request itself when the original
     * service would refuse it: for a type it cannot read, for a document of the wrong
     * shape, or for one its reader cannot parse.
     */
    private JsonNode readCreateBody(RoutingContext ctx) {
        List<Media.Type> accept = acceptOf(ctx);
        if (!contentTypeAccepted(ctx)) {
            return null;
        }
        JsonNode body = readJson(ctx);
        if (body == null) {
            writeFailure(ctx, accept, 400, parseErrorBody());
            return null;
        }
        if (body.isNull()) {
            writeFailure(ctx, accept, 400, Errors.plain("Could not read an object of type class"
                    + " com.example.accessingdatarest.Person from the request"));
            return null;
        }
        Buffer complaint = shapeComplaint(ctx, body, PERSON_TYPE, false);
        if (complaint == null) {
            complaint = nameComplaint(ctx, false, false);
        }
        if (complaint != null) {
            writeFailure(ctx, accept, 400, complaint);
            return null;
        }
        return body;
    }

    /**
     * Reads the document an item write carries: the original service reads a document
     * tree and casts it, reporting the cast it cannot make; a patch that fails to read
     * reports nothing at all.
     */
    private JsonNode readItemBody(RoutingContext ctx, boolean patch, boolean rowExists) {
        if (!contentTypeAccepted(ctx)) {
            return null;
        }
        List<Media.Type> accept = acceptOf(ctx);
        JsonNode body = readJson(ctx);
        if (body == null) {
            // a row that is there is read as a document, one that is not as an entity
            String complaint = patch ? "Could not read payload" : rowExists
                    ? "Could not read an object of type class com.example.accessingdatarest.Person"
                            + " from the request"
                    : null;
            writeFailure(ctx, accept, 400, complaint == null ? parseErrorBody()
                    : Errors.nestedCause(parseError == null ? "" : parseError, complaint));
            return null;
        }
        if (rowExists) {
            String complaint = patch ? "Could not read payload" : "Could not read an object of"
                    + " type class com.example.accessingdatarest.Person from the request";
            if (body.isMissingNode()) {
                writeFailure(ctx, accept, 400, Errors.nestedCause(nodeClass(body), complaint));
                return null;
            }
            if (!body.isObject()) {
                writeFailure(ctx, accept, 400, Errors.nestedCause(nodeClass(body), complaint));
                return null;
            }
            Buffer name = nameComplaint(ctx, true, patch);
            if (name != null) {
                writeFailure(ctx, accept, 400, name);
                return null;
            }
            return body;
        }
        // a missing row reads the way a create does
        if (body.isMissingNode()) {
            writeFailure(ctx, accept, 400, shapeComplaint(NO_CONTENT, NO_CONTENT_LOCATION));
            return null;
        }
        if (body.isNull() && !patch) {
            writeFailure(ctx, accept, 400, Errors.plain("Could not read an object of type class"
                    + " com.example.accessingdatarest.Person from the request"));
            return null;
        }
        Buffer complaint = shapeComplaint(ctx, body, PERSON_TYPE, false);
        if (complaint == null) {
            complaint = nameComplaint(ctx, false, false);
        }
        if (complaint != null) {
            writeFailure(ctx, accept, 400, complaint);
            return null;
        }
        return body;
    }

    /** The parser's complaint without the location it reports. */
    private String parseErrorWithoutLocation() {
        String message = parseError == null ? "" : parseError;
        int cut = message.indexOf("\n at [Source:");
        return cut == -1 ? message : message.substring(0, cut);
    }

    /**
     * Reads the document a property write carries: the original service reads a
     * collection model, refuses a body of another shape, and writes nothing when the
     * body is one.
     */
    private JsonNode readPropertyBody(RoutingContext ctx) {
        List<Media.Type> accept = acceptOf(ctx);
        String raw = ctx.request().getHeader("Content-Type");
        JsonNode body = readJson(ctx);
        boolean noBody = body == null || body.isMissingNode();
        if (raw != null && !contentTypeReadable(raw)) {
            if (multipart(raw)) {
                // the failure happens before any endpoint adds its headers
                writePlainError(ctx, accept, 500, Errors.REASONS_500);
                return null;
            }
            if (!noBody) {
                // the original service routes the write nowhere and reports it as missing
                writeError(ctx, accept, 404, Errors.REASONS_404);
                return null;
            }
            // a body of a type the original service cannot read is refused outright
            writeError(ctx, accept, 415, Errors.REASONS_415);
            return null;
        }
        if (raw == null && !noBody) {
            writeError(ctx, accept, 404, Errors.REASONS_404);
            return null;
        }
        if (body == null) {
            writeFailure(ctx, accept, 400, parseErrorBody());
            return null;
        }
        if (body.isMissingNode() || body.isObject()) {
            return body;
        }
        Buffer complaint = shapeComplaint(ctx, body, MODEL_TYPE, true);
        if (complaint != null) {
            writeFailure(ctx, accept, 400, complaint);
            return null;
        }
        return body;
    }

    /**
     * Answers the request itself when the original service cannot read the type the
     * request declares, and reports whether it can.
     */
    private boolean contentTypeAccepted(RoutingContext ctx) {
        String raw = ctx.request().getHeader("Content-Type");
        if (raw == null || contentTypeReadable(raw)) {
            return true;
        }
        refuseUnreadable(ctx, acceptOf(ctx), raw, 400);
        return false;
    }

    /**
     * Answers a request whose body the original service cannot read: it fails outright on
     * a multi part body and an unusable charset, and reports a type without a reader.
     */
    private boolean refuseUnreadable(RoutingContext ctx, List<Media.Type> accept, String raw, int status) {
        if (multipart(raw)) {
            // the failure happens before any endpoint adds its headers
            writePlainError(ctx, accept, 500, Errors.REASONS_500);
            return false;
        }
        String charset = badCharset(raw);
        if (charset != null) {
            String message = "Invalid mime type \"" + raw + "\": unsupported charset '" + charset + "'";
            writeFailure(ctx, accept, 500, Errors.nestedCause(message, message));
            return false;
        }
        writeFailure(ctx, accept, 400, Errors.plain("No suitable HttpMessageConverter found to"
                + " read request body into object of type class com.example.accessingdatarest.Person"
                + " from request with content type of " + contentTypeMessage(raw)));
        return false;
    }

    /** The document the original service reads a person document as. */
    private static final String PERSON_TYPE = "com.example.accessingdatarest.Person";

    /** The model the original service reads a property document as. */
    private static final String MODEL_TYPE = "org.springframework.hateoas.CollectionModel";

    /** The statement the original's database names when a write carries a value too long. */
    private static final String INSERT_STATEMENT = "insert into person (first_name,last_name,id) values (?,?,?)";
    private static final String UPDATE_STATEMENT = "update person set first_name=?,last_name=? where id=?";

    /** The class name of the document node the original service fails to cast. */
    private static String nodeClass(JsonNode node) {
        String name = node.getClass().getName();
        return "class " + name + " cannot be cast to class com.fasterxml.jackson.databind.node.ObjectNode"
                + " (" + name + " and com.fasterxml.jackson.databind.node.ObjectNode are in unnamed"
                + " module of loader " + LOADER + " @"
                + Integer.toHexString(System.identityHashCode(Service.class.getClassLoader())) + ")";
    }

    /** The loader the original service reads a document with. */
    private static final String LOADER = "org.springframework.boot.loader.launch.LaunchedClassLoader";

    /** True for the content types the original service reads a person document from. */
    private static boolean contentTypeReadable(String raw) {
        if (raw == null || raw.isBlank()) {
            return true;
        }
        Media.Type type = Media.parse(raw);
        return type != null && type.type().equals("application")
                && (type.subtype().equals("json") || type.subtype().endsWith("+json"));
    }

    /** True for the multi part content types, which the original service fails to read. */
    private static boolean multipart(String raw) {
        Media.Type type = Media.parse(raw);
        return type != null && type.type().equals("multipart");
    }

    /** The charset of a content type the original service cannot read, or null. */
    private static String badCharset(String raw) {
        Media.Type type = Media.parse(raw);
        if (type == null) {
            return null;
        }
        String charset = type.parameter("charset");
        if (charset == null) {
            return null;
        }
        try {
            java.nio.charset.Charset.forName(charset);
            return null;
        } catch (Exception ex) {
            return charset;
        }
    }

    /** The content type as the original service reports it in a message. */
    private static String contentTypeMessage(String raw) {
        if (badCharset(raw) == null && Media.parse(raw) != null
                && Media.parse(raw).parameter("charset") != null) {
            return raw.replace(" ;", ";");
        }
        return raw + ";charset=UTF-8";
    }


    /**
     * The request body parsed as a document; null when the body is not a valid document,
     * in which case the original service answers with the parser's complaint.
     */
    private JsonNode readJson(RoutingContext ctx) {
        try {
            // a request without a body reads as no document at all
            if (ctx.body().buffer() == null) {
                return mapper.missingNode();
            }
            return mapper.readTree(ctx.body().buffer().getBytes());
        } catch (Exception ex) {
            parseError = ex.getMessage();
            return null;
        }
    }

    /** The document for a body the original service's parser refuses. */
    private Buffer parseErrorBody() {
        String message = parseError == null ? "" : parseError;
        int cut = message.indexOf("\n at [Source:");
        String complaint = cut == -1 ? message : message.substring(0, cut);
        return Errors.nestedCause(message, "JSON parse error: " + complaint);
    }

    private String parseError;

    /** The acceptable media types of a request. */
    List<Media.Type> acceptOf(RoutingContext ctx) {
        return Media.parseTypes(ctx.request().getHeader("Accept"));
    }

    static String pathOf(RoutingContext ctx) {
        String uri = ctx.request().uri();
        int query = uri.indexOf('?');
        return query == -1 ? uri : uri.substring(0, query);
    }

    private String selfLink(RoutingContext ctx, Requests.Pageable pageable) {
        return Requests.selfLink(ctx, pageable);
    }

    static int totalPages(long totalElements, int size) {
        if (size <= 0) {
            return 1;
        }
        return (int) (totalElements + size - 1) / size;
    }
}
