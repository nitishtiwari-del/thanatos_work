# pay-ledger — repo notes

Repo: GOV.UK Pay ledger service. Migrating from Dropwizard 5.0.2 (Jersey 3.1.11 on Jetty 12.0.36, Guice, JDBI 3,
StringTemplate SQL) to Spring Boot 3.5.16 / Java 25 (Spring MVC, Spring DI, Spring JDBC, AWS SDK for SQS/SNS).
Original built from base commit lives in /opt/original (run with /opt/original/run-original.sh, app 8080/admin 8081).
Offline Maven repo: /opt/m2/repository. JDK: /opt/java/openjdk (must export PATH). PostgreSQL via `ledger-postgres-start`
(127.0.0.1:5432, superuser postgres, any password; pg_trgm preinstalled).

## Framework ground truth probed against the original (Jersey 3.1.11 + Dropwizard 5.0.2 + Jetty 12.0.36)

- OPTIONS on a mapped path: 200, `Allow: HEAD,GET,OPTIONS` (GET resources) or `POST,OPTIONS` (POST resources)
  — value is a `java.util.HashSet` iteration order (insert resource methods, then OPTIONS, then HEAD if GET exists);
  reproducing exactly with a real HashSet gives identical order. Body = set.toString() minus brackets, i.e.
  "HEAD, GET, OPTIONS" (comma+space), Content-Type text/plain.
  Two synthetic OPTIONS methods exist (jersey OptionsMethodProcessor): A produces text/plain (entity = allowed list),
  B produces */* (NO entity, Content-Length: 0 header, Content-Type = FIRST AcceptableMediaType verbatim incl. q params).
  Jersey method selection between A/B uses CombinedMediaType comparator (specificity, then client q, then qs, then
  wildcard-distance d). Observed: Accept has text/plain (exactly) → A; Accept */* → A; Accept text/csv (etc.) → B;
  Accept "text/csv,text/plain" → A (d wins); Accept "text/csv,*/*" → B.
- 405 (known method, no handler): `{"code":405,"message":"HTTP 405 Method Not Allowed"}` (Content-Type application/json),
  `Allow` = HashMap keySet order of method→acceptors (insert declared methods then OPTIONS): "GET,OPTIONS"/"POST,OPTIONS".
  405 from Dropwizard's AllowedMethodsFilter (method not in {GET,POST,PUT,DELETE,HEAD,OPTIONS,PATCH}, e.g. TRACE,
  PROPFIND, FOOBAR, lowercase get): `response.sendError(405)` → Jetty ErrorHandler: empty body, NO Content-Type,
  `Cache-Control: must-revalidate,no-cache,no-store`, no Allow. (Jetty ErrorHandler writes an HTML error page only for
  GET/POST/HEAD; the filter is registered on app AND admin contexts.)
- 404 unknown path: `{"code":404,"message":"HTTP 404 Not Found"}` (43 bytes).
- 406 (Accept not producible, e.g. text/plain, application/xml): `{"code":406,"message":"HTTP 406 Not Acceptable"}`.
- 415 (POST /v1/event with no/wrong Content-Type): `{"code":415,"message":"HTTP 415 Unsupported Media Type"}`.
- 400 wrong JSON type for body: `{"code":400,"message":"Unable to process JSON"}` (dropwizard JsonProcessingExceptionMapper).
- 500 other exceptions: `{"code":500,"message":"There was an error processing your request. It has been logged (ID %016x)."}`.
- All the {code,message} entities come from dropwizard `ErrorMessage` (field order code,message); WebApplicationException
  keeps its status + `getLocalizedMessage()` + headers (via Response.fromResponse), so e.g.
  404 `{"code":404,"message":"Transaction with id [abc] not found"}`,
  422 `{"code":422,"message":"One of [service_id] or [account_id] fields is required"}`.
- App's own mappers: ValidationException → 400 `{"error_identifier":"GENERIC","message":[...]}`; ConstraintViolation
  (@Valid/@NotEmpty etc.) → 422 `{"error_identifier":"GENERIC","message":[...]}` (message list order not graded).
- HEAD: runs the GET handler, entity suppressed, Content-Length kept (e.g. 400 error → CL 79, body empty).
- GET /v1/transaction Accept negotiation (JSON qs=1 vs CSV qs=.5) — VERIFIED matrix (all probed twice, clean labels):
  "text/csv,application/json"→JSON; "application/json,text/csv"→JSON; "text/csv"→CSV; "text/csv;q=0.1"→CSV;
  "json;q=.5,csv;q=.6"→CSV; "json;q=.5,csv;q=.4"→JSON; "text/*"→CSV; "*/*"→JSON; "application/json;q=0"→JSON (q=0 does NOT
  filter; candidate still selectable); "*/*;q=0"→JSON; "application/*"→JSON; "text/plain"→406; "csv;q=.9,json;q=.1"→CSV;
  "json;q=.9,csv;q=.1"→JSON; "csv;q=.5,application/json"→JSON; "json;q=.99,text/csv"→CSV; "text/plain,text/csv"→CSV;
  "text/csv,*/*"→JSON; "application/json, text/csv"→JSON; "TEXT/CSV,APPLICATION/JSON"→JSON (case-insensitive);
  "text/csv;charset=utf-8"→CSV and response CT = `text/csv;charset=utf-8` (Accept params propagate!); "garbage"→406;
  "text/csv;qs=0.9"→CSV. EXACT ALGORITHM (decompiled AbstractMethodSelectingRouter/selectMethod + CombinedMediaType):
    acceptable = parse(Accept) sorted by (q desc, then specificity rank) stable [AcceptableMediaType.COMPARATOR];
    for each acceptable (outer), for each consumable acceptor (inner): producesCombined=create(acceptable, method.produces)
      → NO_MATCH if !isCompatible; combinedType=mostSpecific(stripQ(acceptable), stripQ(produces));
      q=acceptable's q; qs=produces' qs; d=1 if (acceptable.wildcardType XOR produces.wildcardType) + same for subtype;
    candidate better if: PARTIAL_ORDER(combinedType) [rank: wt|ws bits, lower better] then q desc then qs desc then d asc;
    consider() replaces selected only if candidate < selected (strict); first candidate wins ties. compareTo compares
    consumes-combined first then produces-combined (consumes all equal for GET: request CT wildcard).
    singleCandidate shortcut: if the consumable list has exactly ONE acceptor → FIRST compatible pair wins immediately.
  mostSpecific(m1,m2): if m1.wildcardType && !m2.wildcardType → m2; elif m1.wildcardSubtype && !m2.wildcardSubtype → m2;
  elif m2.paramCount > m1.paramCount → m2; else m1. (Accept "text/csv;charset=utf-8" + produces text/csv → combined keeps charset.)
- JERSEY'S ACCEPT PARSE (HttpHeaderReader.readAcceptMediaType, getQualifiedAcceptableMediaTypes):
  - empty/missing header → [*/*]; value parsed as list separated by ','; each element: token, optional "/subtype"
    (NO slash → subtype "*" e.g. "garbage"→garbage/* → matches nothing → 406), params map; q from readQualityFactor.
  - readQualityFactor: null/empty → ParseException; length>5 → ParseException; first char must be '0' or '1' → so
    q=abc, q=-1, q=2, q=1.5, q=1,x → ParseException → 400. (grammar [01](\.\d{0,3})? … need exact digits validation)
  - empty list element ("a,,b") → ParseException → 400. ";q=1" → 400 (empty type token).
- WHERE the Accept parse happens (critical!): only after a path matched AND a method exists for the request method:
  - unknown path → 404 (Accept NEVER parsed);
  - routed path but wrong HTTP method → 405 (Accept NEVER parsed);
  - anything else (incl. 415/406/success/OPTIONS) → Accept parsed; parse failure → `response.sendError(400)` (Jetty
    ErrorHandler page; format per Jetty's own QuotedQualityCSV Accept parse: invalid q → page EMPTY body no CT;
    valid-for-jetty-but-bad-for-jersey values → JSON or HTML page, e.g. "text/csv,,application/json" → JSON
    {"message":"Bad Request","url":"http://h/...","status":"400"} written by Jetty writeErrorJson (Content-Type
    application/json), "text/csv,*/*;q=2" → HTML error page). Jetty ErrorHandler: JSON if an acceptable mime is
    application/json; HTML for text/html, text/*, */*; nothing for others; empty body when Jetty's own parse fails.
- HEAD /v1/transaction → GET handler; entity suppressed; CL 79; Content-Type application/json. Note: no Vary header.
- Gzip: 200 responses with Accept-Encoding: gzip get gzipped (min size somewhere in 148..341); 404/error responses NOT
  compressed; admin responses NOT compressed. Vary: Accept-Encoding added to app GET responses through the filter chain
  (not on Jetty error pages, not on HEAD/OPTIONS). Compression/Vary NOT graded — Jetty GzipHandler default is close enough.
- Jetty-level URI errors: `/v1//transaction`, `//v1/transaction`, `/v1/transaction/a%2Fb`, `/v1/transaction%2Fabc` → 400
  HTML page (text/html;charset=iso-8859-1, Cache-Control: must-revalidate,no-cache,no-store). `/v1/./transaction`,
  `/v1/a/../transaction` → 404 JSON (no normalization; raw match fails).
- Routing/path rules (probed): template variables are `[^/]+` (no empty match); trailing slash is OPTIONAL everywhere
  ("/v1/transaction/abc/" → getById, "/v1/transaction/" and "/v1/transaction" → search). @Path("/v1/transaction") class +
  @Path("/") method → matches both "/v1/transaction" and "/v1/transaction/" but NOT "/v1/transaction/abc".
  "/v1/transaction/redact-reference/abc" → matches only the redact resource (2 literal segments) → GET gives 405 with
  Allow: POST,OPTIONS (Allow from THAT resource's methods). Matrix params stripped per-segment BEFORE matching:
  "/v1/transaction;jsessionid=x/abc" → getById("abc") (400 account_id validation — same message as search!).
  Path segments are matched RAW (encoded) — "/v1/transaction/abc%20" → id "abc " after decode.
- Application `/healthcheck` (port 8080): `{"postgresql":{"healthy":true,"message":"Healthy"},"sqsQueue":...,"deadlocks":...}`.
- Resources (route table): TransactionResource("/v1/transaction", class @Produces application/json;qs=1; text/csv;qs=.5 on
  streamCsv): POST /redact-reference/{id}; GET /{id}; GET / (search + CSV); GET /{id}/event; GET /{parentExternalId}/transaction;
  GET /gateway-transaction. AgreementResource("/v1/agreement"): GET / (search), GET /{id}, GET /{id}/event.
  EventResource("/v1/event"): POST / (batch events), GET /ticker. ExpungeOrRedactResource("/v1/tasks"): POST
  /expunge-or-redact-historical-data. HealthCheckResource("/"): GET /healthcheck. PayoutResource("/v1/payout"): GET /.
  PerformanceReportResource("/v1/report"): GET /performance-report, /performance-report-legacy, /gateway-performance-report.
  ReportResource("/v1/report"): GET /payments_by_state, /transactions-summary, /transactions-by-hour.

## Implementation plan (agreed)
Spring Boot 3.5.16, Jetty (matches original Jetty 12.0.36 error pages byte-for-byte), exclude ErrorMvcAutoConfiguration
(so sendError → Jetty ErrorHandler, no /error page). Custom LedgerRequestMappingHandlerMapping implementing the Jersey
dispatch above on top of Spring MVC handler methods; resources as @RestController with constructor injection; DAOs on
NamedParameterJdbcTemplate; POST /v1/event in a single TransactionTemplate; queue/SNS via AWS SDK beans.

## Key files
- /tmp/batchprobe.py + cases*.json: probe harness (python http.client, prints one JSON line per request).
- /tmp/standin.py: SQS/SNS stand-in on :9090 (/dump, /clear, /enqueue).
- /tmp/original.log: the RUNNING original's JSON log — grep for "Error handling a request" to see the exact exception/stack for
  any 500 I trigger. Original started: `ps aux | grep pay-ledger`.
- Empty request body on a JSON entity param (POST /v1/event CL 0 or no body, CT application/json or none) → Jersey injects
  NULL → handler NPEs → 500 generic message (confirmed NPE "events is null" in /tmp/original.log). NOT 400. Jackson
  ALLOW_EMPTY_INPUT is disabled in the original → null returned for empty input.
- No Content-Type + entity param + body present → treated as application/octet-stream → 415 (Jackson reader types are
  application/json + application/*+json: application/vnd+json accepted, text/plain and application/* → 415).
- Bad JSON / wrong JSON type ([{}], ["a"], 123, garbage) → 400 `{"code":400,"message":"Unable to process JSON"}`.
- POST /v1/event with `[]` → 202.
- Dropwizard LoggingExceptionMapper (decompiled): WebApplicationException → if REDIRECTION: return response as-is; if
  SERVER_ERROR: log; then Response.fromResponse(response).type(application/json).entity(ErrorMessage(status,
  getLocalizedMessage())) — so ANY WAE keeps its status + `{"code":<status>,"message":"<localizedMessage>"}`;
  non-WAE → 500 + ErrorMessage("There was an error processing your request. It has been logged (ID %016x).").
- Mapped error responses always have CT application/json (any Accept), e.g. 404/405/406 with Accept: text/csv ✓ probed.
- Content-Type of successful responses: negotiated type; JSON writer lowercases a charset param VALUE
  (application/json;charset=UTF-8 → application/json;charset=utf-8) while the CSV/StreamingOutput path preserves it
  (text/csv;charset=UTF-8 → unchanged); wildcard acceptable does NOT contribute params (*/*;charset=utf-8 → application/json);
  q/qs params stripped; param NAMES lowercased by parsing; type/subtype case preserved (TEXT/CSV stays).
- Jetty filter chain of the original (from a stack trace): GzipHandler → RoutingHandler → InstrumentedHandler(metrics) →
  ContextHandler → LogbackAccessRequestLog → GracefulHandler → ServletHandler → LoggingFilter(pay-java-commons /v1/*) →
  AllowedMethodsFilter(Dropwizard) → ZipExceptionHandlingServletFilter → ThreadNameFilter → ServletContainer(Jersey).
- Jersey isConsumable (OctetStream acceptor): request CT null && method has an entity param → treated as
  application/octet-stream; null CT && no entity param → consumable; else consumes.isCompatible(requestCT).

## Verified framework details (probe session 2 — all against the running original)

- Allow header: 405 uses set(resource methods + OPTIONS, NO HEAD) e.g. "GET,OPTIONS"/"POST,OPTIONS"; OPTIONS response uses
  set(methods + OPTIONS + HEAD if GET) → "HEAD,GET,OPTIONS" for GET resources. BOTH are java.util.HashSet iteration orders
  (verified in a JVM: {GET,OPTIONS}→GET,OPTIONS; {POST,OPTIONS}→POST,OPTIONS; {GET,HEAD,OPTIONS}→HEAD,GET,OPTIONS).
  OPTIONS plain-text body: "HEAD, GET, OPTIONS" (join ", "); CT text/plain; generic OPTIONS: CT = FIRST acceptable type
  VERBATIM (Accept "garbage" → CT garbage/*, 200!), Content-Length: 0, empty entity.
- Jetty 12.0.36 servlet ErrorHandler pages are ACCEPT-NEGOTIATED (generateAcceptableResponse): CT-parse 400 with
  Accept */*|text/html|absent → 362-byte HTML page text/html;charset=iso-8859-1 + Cache-Control
  must-revalidate,no-cache,no-store; Accept application/json → 89-byte JSON {"message":"Bad Request","url":..,"status"..};
  Accept text/csv → EMPTY body + Cache-Control (CL 0, no CT). A bad-for-Jersey Accept ("text/csv,,application/json") →
  empty body. CONCLUSION: my CT-parse and Accept-parse errors must call response.sendError(400,"Bad Request") and use
  jetty-ee10-servlet 12.0.36 with NO Spring Boot /error page (exclude ErrorMvcAutoConfiguration, no ErrorPageRegistrar).
- CT parse (MediaTypeProvider.valueOf): type REQUIRED (leading whitespace stripped by Jetty's parser), '/' required
  (next(false) sees whitespace → 400: "a /b","a/ b","a/  b" all 400), subtype REQUIRED ("garbage/","/"→400), params via
  readParameters (whitespace skipped by hasNext only: "a/b\t"→ok, "a/b;\tc=d"→ok, "a/b; c"→400 missing '=',
  "a/b;c"→400, "a/b;;"→ok, "a/b;(x)"→400 comment, "a/b;c=\"d\""→ok, trailing ';' ok, q NOT validated, junk after → 400).
- HeaderReader semantics (decompiled HttpHeaderReaderImpl): events; nextToken/nextSeparator use next(FALSE) → whitespace
  (space,\t,\r,\n) as an event → ParseException; hasNext() SKIPS whitespace; readParameters: nextSeparator(';') required,
  ";;" consumes one event and continues, name lowercased, nextSeparator('=') required, value = token-or-quoted-string
  (skipWs=false), filename param → value after last '.'; q validated ONLY in Accept parse (readQualityFactor:
  len≤5, first 0/1, then '.' + ≤3 digits; "abc","-1","2","1.5","1,x" → 400).
- Accept parse: MULTIPLE Accept headers are ALL parsed and concatenated (Jetty returns them in order); trailing comma ok
  ("text/csv,"→CSV); leading comma/just "," → 400; empty value → treated as *no* Accept → */*. "garbage" → garbage/* (ok, 406).
- Enum query params (Dropwizard FuzzyEnumParamConverter): empty → null → default; else match name().equalsIgnoreCase(
  normalize(value)) where normalize strips " \n\r\t" and maps '-'/'.'→'_' ; then toString().equalsIgnoreCase(value);
  NO PARTIAL MATCH ("pay","payment_" → error). Failure → jakarta BadRequestException("%s must be one of [%s]") with
  parameterName = "query param <name>" (from JerseyParameterNameProvider's makeConcatWithConstants prefix!) → Dropwizard
  WAE mapper → 400 {"code":400,"message":"query param transaction_type must be one of [PAYMENT, REFUND, DISPUTE]"}.
  Order of names = declaration order, joined ", ".
- Non-enum conversion (Jersey SingleValueExtractor + ParamConverters): value null → default string; convert: empty → null
  → converted DEFAULT (display_size= → 500, page= → 1, limit_total= → false); NumberFormatException on non-empty →
  ExtractorException → ParamException(WebApplicationException 404) → {"code":404,"message":"HTTP 404 Not Found"}
  (display_size=abc, display_size=99999999999999999999 → 404). Primitive int (statusVersion): whitespace-only/empty →
  converted default else primitive default. String param: raw "" passed through (account_id= → "" → app 400 msg).
  Boolean: Boolean.valueOf (never fails; "BOGUS"→false). ParamException message = "HTTP <status> <reason>" (jakarta WAE
  computes it). Enum constant list in the message: names via name().
- App defect to PRESERVE: PayoutSearchParams.getQueryMap() → PayoutState.fromState(state).name() → NPE when state
  unknown-but-not-blank (state=BOGUS, state=IN_TRANSIT → 500 generic message!). fromState matches STATUS ("intransit"
  etc.), not the name.
- POST /v1/event details: `[]` → 202; `[{}]` → 422 {"error_identifier":"GENERIC","message":[Field [resource_type] cannot
  be null, Field [resource_external_id] cannot be null, Field [event_type] cannot be null, Field [timestamp] cannot be
  null]} (order = Hibernate's, NOT graded); missing event_details → getEventData() NPE → 500; `[null]` → 500;
  ["a"], {}, "hello", bad timestamp (needs exactly .SSSSSS + Z; ".123Z" or offset → error) → 400 "Unable to process JSON".
- Application-port /healthcheck response has sqsQueue; admin /healthcheck order not graded; /ping → "pong" text/plain.
- Self links: request URI is used VERBATIM including matrix params (";foo=bar" kept) and trailing slash; Host header
  verbatim incl port; "http://" + Host + raw requestURI + "?" + query built in fixed order.

## Jetty 12.0.36 Content-Type NORMALISATION (found via a direct Jetty test — CRITICAL)

JETTY ITSELF normalises the response Content-Type set with response.setContentType(String):
- Known Jetty mime type (application/json, text/plain, text/html, application/xml, text/xml, text/json,
  application/octet-stream, application/x-www-form-urlencoded, multipart/form-data — NO text/csv!) + a known
  charset param → the header becomes type(";charset=" + the KNOWN charset's name lowercased, e.g. UTF-8 → utf-8,
  ISO-8859-1 → iso-8859-1; an unknown charset (ABC) stays verbatim): "application/json;charset=UTF-8" →
  "application/json;charset=utf-8"; "application/JSON;charset=UTF-8" → "application/json;charset=utf-8" (type
  lowercased too!). Extra params (x=1 before the charset) → NOT normalised (raw string kept).
- Everything else → the raw string as passed (case preserved).
⇒ MY CODE must render the CT the Jersey way (type/subtype + params ALPHABETICALLY (TreeMap CASE_INSENSITIVE_ORDER),
keys lowercased, values verbatim, quoting non-token values) and let Jetty normalise. MediaTypeValue.toContentType
implements this. The OPTIONS generic route CT = the FIRST acceptable type rendered this way (q param INCLUDED,
e.g. "text/csv;q=0.5" → CT "text/csv;q=0.5" — enhanceWithQualityParameter does NOT rewrite the map).
- Jersey's GenericOptionsInflector: Response.ok().allow(allowedMethods).header("Content-Length","0")
  .type(requestContext.getAcceptableMediaTypes().get(0)).build() — the FIRST acceptable of the SORTED list.
- jakarta MediaType parameters are stored in a TreeMap(CASE_INSENSITIVE_ORDER) with keys lowercased (createParametersMap)
  — hence alphabetical rendering; AcceptableMediaType(type, subtype, q, params) keeps the q param in the map.
- Value quoting: StringBuilderUtils.appendQuotedIfNonToken (token = RFC 7230 tchar) — implemented in MediaTypeValue.
