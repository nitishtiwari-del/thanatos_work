# traccar → Helidon SE migration — working notes

Authoritative oracle: `/tmp/orig/oracle/tracker-server.jar` + `config-full.xml`; run from `/tmp/orig/run`
(so `./schema` resolves); `java -Djdk.net.hosts.file=/tmp/hosts -jar /tmp/orig/oracle/tracker-server.jar /tmp/orig/config-full.xml`.
DB: `jdbc:h2:/tmp/orig/data/database` sa/"", admin user 1 `admin@local` password `Test1234!`
(prior agent set it; salt/hash stored). Raw probe helpers: `/tmp/orig/probe.py` (raw(name, method, path, headers, body))
and `/tmp/rawreq.py <port> 'raw request'`. Captures in `/tmp/orig/caps/`. Oracle request log `/tmp/orig/reqlog2.log`.
H2 snapshot copy (oracle locks file): `/tmp/dbsnap/` + `/tmp/dbq/Q*.java` helpers.

## Environment quirks
- Chained `javac && java` in one command sometimes swallows output — run separately.
- tracker-server.jar manifest `Class-Path: lib/...` pulls all of `target/lib` when the jar is on `-cp`.
- `Class.getMethods()` order is NOT stable across JVMs/processes (byte-buddy/Mockito agent changes it).

## Negotiation ("Rule S", verified against 20+ oracle probes incl. reports & OPTIONS routes)
Accept parsing (Jersey AcceptableMediaTypeListReader): parse comma entries, q from `;q=` (default
1000), then **stable sort**: quality DESC, then PARTIAL_ORDER rank ASC (rank = (wt?1:0)<<1|(wst?1:0):
concrete=0, subtype-wildcard=1, type-wildcard=2). No Accept header → [(*/*,q1000)]. Unparseable → 400.
Candidates (routes for path+method) sorted (stable): consumedTypes (empty→[*/*]) then producedTypes
via MEDIA_TYPE_LIST_COMPARATOR = PARTIAL_ORDER of the LAST element ASC, then combined ranks.
Selection: iterate acceptables in sorted order; for each, iterate candidates in sorted order;
skip incompatible produces; combined = mostSpecific(stripQ(acc), prod): acc.wt wildcard → prod;
acc.wst wildcard && prod concrete → prod type + acc subtype; else acc. q = acc quality, qs = prod
quality-source (always 1000 here), d = b2i(acc.wt XOR prod.wt) + b2i(acc.wst XOR prod.wst).
Pick best within this acceptable: (combined rank ASC, q DESC, qs DESC, d ASC); tie → first candidate.
**IF any candidate matched this acceptable → STOP** (later acceptables never considered; a
higher-quality later entry still wins because sorting puts it first). Nothing matched → 406.
Validation (reports/route [excel,json]): no-Accept→EXCEL, json→JSON, excel→EXCEL, */*→EXCEL,
*/*;q=.5+json→JSON, json;q=.5+*/*→EXCEL, */*+json→JSON, text/plain+*/*→EXCEL, text/*+json→JSON,
text/csv→406. OPTIONS route [text/plain, */*]: text/plain or */* or text/* → plain body 24B;
json/html/csv or "json,text/plain" or "text/csv,json" → empty CL=0, CT=first raw Accept entry;
"text/plain,json"→plain; "json;q=.9,text/plain"→plain; "text/plain;q=.9,json"→empty.

rsAcceptor.compareTo: combinedProduce rank asc, then q desc (QUALITY_VALUE_COMPARATOR on Integer),
then qs desc, then d asc (d = b2i(acc.wildcardType XOR prod.wildcardType) + b2i(acc.wildcardSubtype XOR prod.wildcardSubtype)).
Strictly better replaces; ties keep first. If no primary (not readable+writeable) → secondary.
isWriteable: Response/Void → true, else any writer accepts (Stream→traccar StreamWriter, beans→Jackson).
Missing: all candidates non-consumable → NotSupportedException(415); no acceptable match → NotAcceptableException(406).
**Oracle tie-break order (Accept */*):** reports/route→EXCEL, events→JSON, summary→JSON, trips→EXCEL, stops→EXCEL,
combined→JSON (only json), geofences→JSON (only json). Register the two handlers per endpoint in the order
that wins: route [excel,json], events [json,excel], summary [json,excel], trips [excel,json], stops [excel,json].
Multi-entry Accepts: first *matching* acceptable entry determines winner (json,json) d=0 beats (*/*,*) d=2.

## Error handling (two distinct paths!)
1. **Handler/routing exceptions inside Jersey** (resource throws WAE; NotAcceptableException at method
   selection): mapped by `ResourceErrorHandler` (ExceptionMapper<Exception>): showStackTraces → entity = full
   `printStackTrace()` text; WAE → `Response.fromResponse(wae.getResponse()).entity(message)`; other → 400.
   Response CT = application/json when Accept allows (body is RAW text, NOT json-quoted). If Accept
   incompatible (e.g. text/csv, application/xml, application/vnd…excel) → the *entity write fails* →
   container error page: 406 status is replaced by the mapped status?? NO: observed = 406 + no CT + body is
   stack trace of the *NotAcceptableException* (routing 406 writes fine — no writer needed?).
   ⇒ Simple rule verified: mapped-error responses are written with CT application/json unless the request's
   Accept matches none of (json writers) in which case Jersey falls back to a no-CT write of the same bytes.
2. **No matching resource method (NotFoundException) or unwritable/other container-level failures** →
   Jersey gives up → servlet `sendError` → **Jetty 12.1.13 ErrorHandler** page:
   - `Cache-Control: must-revalidate,no-cache,no-store` always present.
   - Accept absent → text/html;charset=iso-8859-1 (default mime). Accept present → iterate
     getQualityCSV(ACCEPT, MOST_SPECIFIC_MIME_ORDERING): "text/html"|"text/*"|"*/*"→html,
     "text/json"|"application/json"→json, "text/plain"→plain, else nothing (0 bytes).
   - html: `<html>\n<head>\n<meta http-equiv="Content-Type" content="text/html;charset=ISO-8859-1"/>\n<title>Error 404 Not Found</title>\n</head>\n<body>\n<h2>HTTP ERROR 404 Not Found</h2>\n<table>\n<tr><th>URI:</th><td>http://host/path</td></tr>\n<tr><th>STATUS:</th><td>404</td></tr>\n<tr><th>MESSAGE:</th><td>Not Found</td></tr>\n</table>\n<hr/><a href="https://jetty.org/">Powered by Jetty:// 12.1.13</a><hr/>\n\n</body>\n</html>\n`
   - json: `{\n"message":"Not Found",\n"url":"http://localhost/api/users/999999",\n"status":"404"\n}` (no Cache-Control? has it)
   - plain: `<status> <message>` style, charset iso-8859-1.
   - Servlet sendError(500,"Request failed.") for Jersey-internal failures.

## Session / cookie (Jetty ee10 SESSIONS + JDBC store, web.persistSession)
- Cookie `JSESSIONID`, Path=/, HttpOnly, SameSite=Lax, Max-Age=1800 + matching `Expires` attr.
  Cookie value = `node` + 26 random chars + **`.node0`** (worker suffix, Jetty default workerName=node0).
- Set-Cookie is written when the session is new (login) or when the incoming cookie value lacks the
  `.node0` suffix; NOT rewritten when the request already carried the suffixed id.
- Every response that writes a session cookie also gets `Expires: Thu, 01 Jan 1970 00:00:00 GMT`
  (Jetty `Response.putCookie` adds HttpFields.EXPIRES_01JAN1970 unless an Expires header exists).
- Logout DELETE /api/session → 204, no Set-Cookie; session invalidated (subsequent → 404).
- Sessions survive SIGTERM + restart (JDBC store); stale unsuffixed ids keep working.
- Tables: JETTYSESSIONS (SESSIONID, CONTEXTPATH, VIRTUALHOST, LASTNODE, ACCESSTIME, LASTACCESSTIME,
  CREATETIME, COOKIETIME, LASTSAVEDTIME, EXPIRYTIME, MAXINTERVAL, MAP blob) — must keep schema-compatible.

## Response header order (observed)
Server, Date, [Set-Cookie], [Expires epoch], [Content-Disposition], Content-Type, CORS ×4
(Allow-Headers, Allow-Credentials, Allow-Methods, Allow-Origin), Content-Length, Connection.
Excel responses: `Content-Disposition: attachment; filename=report.xlsx` BEFORE Content-Type.
CORS filter adds: Access-Control-Allow-Headers: origin, content-type, accept, authorization;
Access-Control-Allow-Credentials: true; Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS;
Access-Control-Allow-Origin: *.

## Per-run variable values (do NOT try to match these)
- `ImmutableCollections.SALT` is random per JVM run, so `SetN` iteration order (e.g. the notificators
  list from `Collectors.toUnmodifiableSet()`) varies per restart in the ORIGINAL as well. HashSet order
  is NOT salted (deterministic) - the OPTIONS Allow header order matches exactly between servers.
- Jersey stack traces in error bodies differ in length; the first line's exception class is unavoidable
  (org.traccar.api.ApiException vs jakarta.ws.rs.WebApplicationException).

## Late findings (request log / OPTIONS / sessions)
- Request log lines now match the oracle byte for byte except stack-trace body lengths:
  `IP - userId [date] "METHOD http://host/path?query HTTP/1.1" status entityBytes`.
- OPTIONS: Allow = String.join(",", hashSet) where hashSet = path methods + OPTIONS (+HEAD if GET),
  body = String.join(", ", hashSet), Content-Type: text/plain, status 200.
- The session cookie is written by the container BEFORE the entity is sent: persist the session
  (Set-Cookie) BEFORE writeResponse/writeError in ApiRouter.handle, not after (response.send() commits).
- The original sets the cookie JSESSIONID=node<random>.node0; Path=/; Expires; Max-Age=<timeout>;
  HttpOnly; SameSite=Lax (or ; Secure; SameSite=None for 'none').
