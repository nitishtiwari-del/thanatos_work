# commons-cli JavaScript port — working notes

Repository = `apache/commons-cli` at base commit `d7461332` migrated to a Node.js ES-module package.
Reference command: `/opt/reference/bin/commons-cli` (Java 25, TZ=UTC, LANG=C, LC_ALL=C).
Compare with: `printf '%s\n' '<req>' | /opt/reference/bin/commons-cli` (writes 1 JSON line per request line).

## Protocol essentials (from /opt/reference/ReferenceCli.java header)
- Reads stdin UTF-8, splits at "\n", one JSON request per non-empty line, one ASCII JSON response line each.
- Exit 0 unless any error reported (top-level or inline in results) → 1. Any argv → USAGE on stderr, exit 2.
- Response member order fixed by the view builders (LinkedHashMap). stdout/stderr members appended when non-empty.
- Response JSON: ASCII only; `"`/`\` escaped, \b \t \n \f \r, other <0x20 or >=0x7f as `\uXXXX` lowercase (lone surrogate = one escape). Numbers are integers in decimal (Java Integer/Long printed directly).
- Object members order: errView = {"name","message", then per-exception members}; OPTVIEW = {"opt","longOpt","argName","description","args","optionalArg","required","type","valueSeparator","since","deprecated","values","string"}; GROUPVIEW = {"names","required","selected","string"}; compact = {"opt","longOpt","values"}; DEPVIEW = {"description","since","forRemoval","string"}; OPTIONSVIEW = {"options","required","string"}; formatterView = {"opt","longOpt","bothOpt","argName","description","since","required","syntax"}; tableView = {"caption","styles","headers","rows"}; obj() = {"class","string"|"items"}.
- parse result per PARSE = {"args","options","queries","handled"?}; error = {"error":ERR}.

## Java behaviours to emulate (verified against reference)
- Date parse uses SimpleDateFormat("EEE MMM dd HH:mm:ss zzz yyyy"), lenient, en_US, TZ UTC.
  - Weekday/month names: short AND long forms, case-insensitive. Trailing junk ignored (partial parse OK → unparsed fields default to *now* ⇒ time-dependent ⇒ not graded).
  - Numeric fields parsed greedily (any digit run), lenient normalization in Calendar (HH 25 → +1d, day 32 → next month, Feb 30 → Mar 2, etc.).
  - yyyy accepts a leading '-': negative year means BC; Date.toString prints year<=0 as (1-year) and weekday via the Julian calendar before the 1582-10-15 cutover.
  - Date.toString: "EEE MMM dd HH:mm:ss zzz yyyy" with 2-digit zero-padded day, HH/MM/SS padded; zone display name "UTC" (TZ=UTC).
  - Zone names (from probe, en_US CLDR specific names): recognized: UTC,GMT,EST,MST,HST,PST,CST,CDT,EDT,JST,KST,HKT,IST,BST,WET,EET,CET,CEST,MSK,AEST,ACST,AWST,NZST,NZDT,PDT,WAT,CAT,EAT,AST,AKST,HAST,SST,PKT,WIB,WIT + long "Coordinated Universal Time","Greenwich Mean Time","Japan Standard Time","China Standard Time","India Standard Time". NOT recognized: Z, UT, PRC, SGT, America/New_York, "Central European Time","Korea Standard Time","Hong Kong Time","Singapore Time", GMT+5 (needs 2-digit hour), GMT-5:30, "GMT 5".
  - GMT±HH:MM / ±HHMM custom offsets OK (2-digit hours required).
- Only fixed-offset zone names over 1995–2025 are graded (non-fixed/DST and deprecated 3-letter IDs excluded per task).
- java.text.ParseException message: `Unparseable date: "<text>"`; createDate wraps: IllegalArgumentException with message `org.apache.commons.cli.ParseException: java.text.ParseException: ...`.
- Double toString (Java): shortest digits; plain when 1e-3 <= |d| < 1e7 else d.dddE±x (at least one fraction digit). Implement via JS toExponential() + reformat.
- Properties = Hashtable: capacity 11, threshold 8, rehash to 2n+1 when count >= threshold *before* add; propertyNames()/toString() iterate table index order, newest entry first within a bucket; String.hashCode() = 31*h + c (32-bit signed).
- Option.hashCode() = Objects.hash(longOption, option) = 31*(31 + hash(longOpt)) + hash(opt) with 0 for null.
- OptionValidator: isJavaIdentifierPart for chars + extra '?' '@' for first char, '-' for later chars; errors: "Illegal option name '%s'." (first char, printed as char), "The option '%s' contains an illegal character : '%s'.", "Empty option name."
## Formatter check-order model (verified vs 638 probe cases, 0 mismatches)
Per conversion an ordered list of checks runs before the argument fetch (x/o's second bad-flag
check runs after it): width('-'/'0' without width → MissingFormatWidthException with the
specifier text in canonical flag order) → precision (c/d/o/x → IllegalFormatPrecisionException) →
combo ('+'+' ' or '-'+'0' → IllegalFormatFlagsException `Flags = '...'` canonical order
'-#+ 0,(') → bad-flag sets (FormatFlagsConversionMismatchException `Conversion = X, Flags = <set
∩ flags sorted by '-#+ 0,('> — s/S: [{+' 0,(}, {#}]; b/B/h/H: [{#}, {+' 0,(}]; c/C: [{#+' 0,(}];
d: [{#}]; o/x/X: [{,}, {+' (}]; e/E: [{,}]; g/G: [{#}]; f/F: []; a/A: [{,(}]) → argument fetch →
remaining bad checks → type check → code point. MissingFormatArgumentException message is
`Format specifier '<text>'`. Uppercase conversions (B/S/H/E/G/X/A plus C) uppercase the whole
output. Non-finite: NaN/Infinity, parenthesised for negatives with '('; no zero padding.
%a of ±0 prints exponent 0. %g shows the point only when it prints places. FLOAT/INTEGER widths
use both '-' and '0' without width; GENERAL only '-' (s) — b/h check '#' first, then width.

## Reference front end — hard facts (ReferenceCli.java body)
- JSON reader: objects = LinkedHashMap (duplicate names: last wins), numbers = Double.parseDouble
  (so `1` → Double 1.0), raw chars < 0x20 rejected, `\u` = exactly 4 hex digits (uppercase A-F ok).
- int values require `d == Math.rint(d)` and int range; OBJECT: Integer when integral in int
  range, Long when integral in [-2^63,2^63), else the Double; `{"$type","value"}` → valueOf
  (NumberFormatException → RequestError "bad value").
- guarded(): library exception during a call → {"error": ERR} result; RequestError propagates
  (aborts the request; results computed before it are lost).

## Verified against the reference (2026-11-10, corpus /tmp/corpus, 763 responses, 0 diffs)

- Diff harness: /tmp/diff.py FILE... (env TZ=UTC LANG=C, node bin/commons-cli.js vs
  /opt/reference/bin/commons-cli). Corpus generator: /tmp/corpus.py.
- JDK 25 BigInteger(String) exact parse: lastIndexOf('-')/lastIndexOf('+') sign check
  ("Illegal embedded sign character" unless the sign is alone at index 0), leading zeros
  skipped, digits parsed in groups of 9 (first group = numDigits % 9 or 9); the group that
  fails Long.parseLong gives `For input string: "<group>"` (NOT the whole string);
  cursor==len after sign → "Zero length BigInteger".
- JDK 25 BigDecimal(String): mantissa length (after the leading sign) > 18 → a different
  parser whose invalid-char message is `Character array is missing "e" notation
  exponential mark.` (no character named); ≤ 18 → `Character X is neither a decimal digit
  number, decimal point, nor "e" notation exponential mark.`; second '.' → "Character array
  contains more than one decimal point."; exponent: sign then digits, non-digit → "Not a
  digit.", no digits → null message; leading zeros stripped then > 10 digits → "Too many
  nonzero exponent digits."; then scale - exp must fit int → else "Exponent overflow.";
  NO digits at all → "No digits found." (checked AFTER the exponent is parsed, before the
  overflow check); "" → null message. Both probes in /tmp/probe/ProbeBD*.java.
- nullDeref mapping in front/request.js: JS TypeError "Cannot read/set properties of null|
  undefined" → java.lang.NullPointerException with message null (Java NPE with helpful
  messages suppressed). Verified for OptionFormatter(null), HelpFormatter.findWrapPos(null).
- TextStyle.pad with a null alignment → NPE (Java switch on null enum); added explicitly.
- JStringBuilder.append(text, start, end) now does the range overload (Java Appendable).
- Option.Builder fields renamed (optName, argNameValue, requiredValue, ...) to avoid
  field/method name collisions in JS; OptionFormatter exposes static Builder/from/builder;
  OptionBuilder object gained create() and hasOptionalArg(); TypeHandler constructor takes
  the converter map (Java's public ctor), PatternOptionBuilder uses new TypeHandler(map).
- TextHelpAppendable queues are JS arrays (queue.add → push).
- The parse op: one parser + one Options serve all PARSE entries (state carries over).
- parseCall dispatch: hasAction → parse(options, props, action, args); hasProps&&hasStop →
  parse(options,args,props,stop); hasProps → parse(options,args,props); hasStop →
  parse(options,args,stop); else parse(options,args).
- commandLineResult: {"args","options" (compact),"queries","handled"? from the mark}.
- QUERY_OVERLOADS/selectorAllowed: getOptionCount forbids OptionGroup; getOptionObject only
  char/String; getOptionProperties only String/Option; second types ""/String/Object/Object[]
  /Supplier.
- optionFormatter op: builder → build(option); copy → new Builder(f) + copy calls → build;
  toArgName runs against the LAST builder (or a fresh one).
- textHelp op: ProbeAppendable (protected members reachable); "text" always present.
- help op: "text" only when an APPENDABLE was given (else System.out).
- helpFormatter op: "writer" only when printWriter was true; `printed()` returns the StringWriter
  text for PrintWriter-parameter calls; renderOptions/renderWrappedText take a StringBuffer
  initial content (non-null) and return its final content.
- Option spec forms: {"new"}, {"builder","of","terminal"}, {"optionBuilder","create"},
  {"ref"}; optional "then" (setters) and "id". optionBuilder checks ALL calls before running any.
- Options spec: array of calls or {"pattern": S}. group spec: {"id","calls"} or {"ref"}.
- exit code: `failed |= request.failed` where request.failed is set by error(); inline errors in
  results do NOT set request.failed — the exit status is 0 unless a TOP-LEVEL error occurred!
  (Checked: `if (!(parsed instanceof CommandLine)) return parsed;` — inline {"error"} results do
  not set failed.) Careful: `error()` sets request.failed = true, and it is only called for
  top-level errors and Wrapped... BUT guarded() → error(w.getCause()) for call results DOES call
  error() (which sets failed) — so INLINE call errors DO set failed. Verified: a request whose
  call throws gives exit 1. parse errors → {"error"} result in the parses list → also failed.


## URL model (probes p32-p41, 1558 cases verified, from javap of java.net.URL/URLStreamHandler/IPAddressUtil)
- Handlers: http, https, file (separator replace = no-op on Linux), ftp, jar, mailto, jrt. Others → `unknown protocol: <lower>`.
- Constructor: trim leading/trailing chars <= ' ' (0x20) → skip case-insensitive "url:" prefix → if spec[start]=='#': NO protocol scan
  → else scan to first '/' (no protocol) or ':' (protocol = lowercased, validated: first char isLetter, rest isLetterOrDigit/'.'/'+'/'-';
  invalid → "no protocol: " + ORIGINAL spec) → handler lookup → strip ref at first '#' from start (`ref = spec[hash+1..trimmed limit)`, limit = hash).
- Any exception from the handler that is not MalformedURLException is wrapped: MalformedURLException(e.getMessage()) — a null
  message stays null (JavaError.javaMessage = null; toString gives just the class name).
- Default parseURL (http/https/file/ftp/jrt): strip query at first '?' of the WHOLE spec (if < limit) → if spec starts with "////"
  (4+ chars) NO authority → else if "//": authority = host = up to first '/'/'?'/end; '@': first != last → userInfo=host=null (host "");
  else split. Bracketed: close=host.indexOf(']') <= 2 → "Invalid authority field: <authority>"; inner invalid IPv6 →
  "Invalid host: <bracketed>"; after ']': not ':' → "Invalid authority field: <authority>"; ':' with nothing after → port -1;
  else parseIntRange. Non-bracketed: port = parseIntRange at first ':' if text after it; host = before ':'. port < -1 →
  "Invalid port number :<port>". Non-empty authority → path = "". Then file: rest = spec[start..limit); starts '/' → path = rest;
  else path null/empty: authority != null → "/"+rest else rest.
- toString: proto + ':' + (authority non-null && non-empty → "//" + authority) + path + (query != null → '?' + query) + (ref != null → '#' + ref).
- setURL checks (all wrapped into MalformedURLException): checkHostString(host) → host mask illegal codes: 0x00-0x1f, 0x7f, space,
  " # / : < > ? @ [ \ ] ^ ` { | } + fullwidth 0x2047 0x2048 0x2049 0x2100 0x2101 0x2105 0x2106 0x2a74 0xfe4b 0xfe4c 0xfe5f 0xfe6b
  0xff03 0xff0f 0xff1a 0xff1f 0xff20 → "Illegal character found in host: " + describeChar. Bracketed host: inner must be valid IPv6
  (else "Unrecognized IPv6 address format" — unreachable: parseURL checks first), scope (text from '%' INCLUSIVE) scanned with
  {ctrl, # / ? [ \ ] 0x7f} → "Illegal character found in IPv6 scoped address: ". checkUserInfo(userInfo): {ctrl, # / ? @ [ \ ] 0x7f}
  → "Illegal character found in user-info: ". checkAuth(authority): {ctrl, # / ? \ 0x7f} → "Illegal character found in authority: " (unreachable in practice).
- describeChar(c): c < 0x20 || c == 0x7f → LF/CR/"control char (code=N)"; 0x5c → "'\\'"; else "'" + c + "'".
- IPv6 (textToNumericFormatV6): leading ':' must be followed by ':' (and is consumed up front); '%' at the end → invalid; text before '%'
  is the address; groups of up to 4 hex digits (Character.digit, Unicode Nd accepted!), one "::" (recorded, not bytes-counted), a ':' with
  digits before it closes the group (2 bytes) — ':' as the LAST char is invalid; '.' → the group's text to the end must be a valid IPv4
  with EXACTLY 3 dots (4 bytes) and ends the parse; > 16 bytes → invalid. End: last digits close a group (2 bytes). Valid iff
  (no "::" → exactly 16 bytes) or ("::" → NOT 16 bytes).
- IPv4 (textToNumericFormatV4): length 1..15; parts of decimal digits (Character.digit — Unicode digits OK); '.' → part must be
  non-empty, <= 255, and at most 3 dots; last part: value < 1 << ((4 - dots) * 8) (may span remaining bytes).
- parseIntRange (Integer.parseInt(CharSequence,begin,end,radix) — JDK 21+ messages; indices RELATIVE to the range, text = the range):
  empty → `For input string: ""`; lone '+'/'-' → `Error at index 1 in: "<text>"`; first char not sign and not a digit → index 0;
  else the first bad digit's index; overflow: `result < multmin` (before multiply) or `result*10 < limit + digit` → the CURRENT index.
  multmin = trunc(limit/10); negative accumulate; limit = -MAX or MIN for '-'.
- jar handler: finds '#' at/after limit again: ref = spec[hash+1..END) (NOT the trimmed limit!), refOnly = (hash == start);
  checkNestedProtocol(spec[start..limit)) — starts with "jar:" (case-insensitive) → NPE "Nested JAR URLs are not supported";
  isAbsolute = the WHOLE spec starts with "jar:" (case-insensitive) — false for "url:jar:..." or "\tjar:..."! Absolute: bangSlash =
  last "!/" (the '!' followed by '/' — indexOfBangSlash returns index after '!'; scans from the end, retrying before a bad '!');
  -1 → NPE "no !/ in spec"; inner = new URL(spec[0..bangSlash-1)) → failure → NPE "invalid url:" (the jar name is FILTERED OUT of
  messages: the runtime's jdk.includeInExceptions=hostInfoExclSocket makes NonSocketInfo print, JarInfo print nothing, and
  formatMsg TRIMS, so "invalid url: %s %s" → "invalid url:"); file = the WHOLE spec[start..limit) verbatim (NOT the inner URL's
  toString); ref kept. NOT absolute and NOT refOnly → parseContextSpec → NPE with a NULL message → "java.net.MalformedURLException"
  (no colon). refOnly and not absolute → file = null → toString = "jar:" + (ref != null → "#"+ref).
- mailto: file = spec[start..limit); file.isBlank() → RuntimeException "No email address" (wrapped); 6-arg setURL: path/query split at
  the LAST '?', ref = null → toString = "mailto:" + file (no ref, no query marker — query re-joins).

## Files done (src/main/js/java/)
errors.js (JavaError with javaMessage/toString), system.js (PrintStream buffering + line separators), character.js (isLetter,
isJavaIdentifierPart, digit, isDecimalDigit...), numbers.js (JNumber/JByte..JDouble, parseDecimalInteger with "For input string"
messages, doubleToString, floatToString, shortest digits), bignum.js (BigInteger/BigDecimal for NumberUtils), rounding.js
(RoundingMode + HALF_UP/HALF_EVEN...), hashtable.js (Properties), formatter.js (String.format), date.js (parseDate/JDate),
url.js (URL + parseIntRange).

## JDK 25 java.util.Properties / Hashtable (verified by javap + reflection + 53-case differential)
- **java.util.Properties** in JDK 25.0.5 wraps a `ConcurrentHashMap` (field `Properties.map`); the classic Hashtable fields it
  inherits are always null. Modeled in hashtable.js `Properties`: lazy table, first put creates 16 buckets; index =
  spread(hash) & (n-1) with spread = (h ^ (h>>>16)) & 0x7fffffff; bins scanned UPWARD from 0; within a bin insertion order
  is kept (new entries append at the tail; replacing a value leaves the entry in place). Resize (transfer) when count >=
  n - (n>>>2) (12, 24, 48...) or when a bin would exceed 8 entries and n < 64 (treeifyBin degrades to resize): doubles the
  table, splitting each bin's entries over the new bins in order. toString/keys/entrySet = CHM order.
- **Properties.propertyNames()** = `new Hashtable()` (the CLASSIC JDK 25 Hashtable: capacity 11, loadFactor 0.75,
  threshold 8, new entry at the HEAD of its bucket, rehash to 2n+1 when count >= threshold walking old buckets DOWNWARD)
  filled with the CHM-ordered entries, then `keys()` whose Enumerator walks buckets DOWNWARD (index = table.length, entry =
  table[--index]) and each bucket's chain from head (newest) to tail. So propertyNames order generally differs from
  toString order. Modeled in hashtable.js (Hashtable class + Properties.propertyNames). 53/53 differential cases pass.
- Hashtable.toString uses the same downward Enumerator (entrySet().iterator()), so a plain Hashtable prints reversed
  relative to classic-JDK order; Properties overrides toString with CHM order.
- java.util.HashMap/HashSet in JDK 25 remain classic (upward scan), irrelevant here beyond HashSet dedup by identity.

## Probe index p50-p53 (ReferenceCli)
- p50b/p51/p52/p53: File normalization (UnixFileSystem.normalize: a//b->a/b, a/b/->a/b, //->/, /->/, a/->a, ""->"",
  a///b/->a/b); UnixPath keeps text verbatim (class sun.nio.fs.UnixPath, toString = input unchanged);
  ClassCastException from Class.cast = "Cannot cast java.lang.Long to java.lang.String" (JDK 25 format);
  StringIndexOutOfBoundsException from String.charAt = "Index 0 out of bounds for length 0";
  createDate bad -> IllegalArgumentException wrapping ParseException wrapping java.text.ParseException
  ("...Unparseable date: \"bad\""); createNumber -> ParseException(NumberFormatException "For input string: \"x\"");
  getValue(int) on empty values -> null; addValue -> UnsupportedOperationException with the exact message;
  Options.toString with null key option -> "{null=[ Option null :: null :: class java.lang.String ]}";
  properties with value not yes/true/1 (case-insensitive) skip the option.

## ReferenceCli front end — verified facts (whole file re-read this session)
- main: reads ALL stdin, decodes UTF-8 (U+FFFD for malformed, BOM kept), split("\n", -1), skips empty lines.
  Responses accumulate in a StringBuilder written at the END as US-ASCII bytes; exit 1 iff any request failed, 0 else;
  any argv -> USAGE on real stderr, exit 2.
- Per request: fresh stdout/stderr capture buffers (UTF-8 PrintStream); stdout/stderr members only when non-empty,
  added LAST, also on top-level error responses.
- JSON reader: objects LinkedHashMap (member order kept), arrays ArrayList, all numbers Double.parseDouble(substring),
  strings allow \uXXXX incl. lone surrogates; raw chars < 0x20 rejected; trailing content after the value -> malformed JSON.
- integer(v)/Call.i(v): v must be Double with d == Math.rint(d) and in int range else RequestError("bad member: X") /
  "bad arguments: SIG". char: one-code-unit string. Call.s(i): string or null.
- guarded(body): RequestError rethrown; Wrapped -> error(cause); any other Throwable -> error(t). error() sets failed=true
  and returns {"error": errView(t)}: name = "RequestError" for RequestError else getClass().getName(); message = getMessage()
  (may be null); plus cli-exception members (option/matchingOptions/option/group/missingOptions per exception type).
- Spec-build exceptions (option/group/options/optionBuilder/format builders, helpOp builder.get(), optionFormatterOp
  build) become the TOP-LEVEL error (Wrapped in Java; in JS: propagate to the request handler).
- ops: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help, optionFormatter, textHelp,
  textStyle. member(req, name) = calls or [].
- parseOp: one parser + one Options shared by all PARSE entries (state carries over). DefaultParser builder members in
  order: allowPartialMatching, stripLeadingAndTrailingQuotes (Boolean may be null), deprecatedHandler; else
  new DefaultParser(allowPartialMatching) or new DefaultParser(). parse dispatch: hasAction ->
  DefaultParser.parse(options, props, action, args); props&&stop -> parse(o,args,props,stop); props -> parse(o,args,props);
  stop -> parse(o,args,stop); else parse(o,args). Result: commandLineResult or the {"error"} object (queries skipped).
- commandLineResult: {"args": [...getArgList()], "options": [compact...], "queries": [...], "handled"?}: compact = opt,
  longOpt, values. "handled" = handled.subList(mark, end) only when a "collect" handler exists.
- CommandLine query dispatch (QUERY_OVERLOADS): names hasOption, getOptionValue("","String","Supplier"),
  getOptionValues, getOptionCount, getOptionObject, getOptionProperties, getParsedOptionValue("","Object","Supplier"),
  getParsedOptionValues("","Object[]","Supplier"); selector t0 in char/String/Option/OptionGroup, with
  selectorAllowed: getOptionCount no OptionGroup; getOptionObject only char/String; getOptionProperties only String/Option.
  Signature parse: name before "(", types = substring between parens split ","; types.length > 2 -> unknown;
  t1 empty with 2 types or t1 not in list -> unknown method. Bad option/group specs in a selector -> RequestError.
- optionOp calls include getConverter(String) -> obj(option.getConverter().apply(v)); getType() -> obj; equals(Option),
  equals(String), clone() -> optView, plus all getters and "then" setters (return null).
- optionsOp calls: addOption(Option)/(String,String)/(String,boolean,String)/(String,String,boolean,String),
  addRequiredOption, addOptionGroup, addOptions, getMatchingOptions(String), getOption(String), getOptionGroup(Option),
  getOptions(), getRequiredOptions(), hasLongOption(String), hasOption(String), hasShortOption(String), toString().
- groupOp calls: addOption(Option), setRequired(boolean), setSelected(Option) (AlreadySelectedException -> error result),
  getNames(), getOptions(), getSelected(), isRequired(), isSelected(), toString().
- patternOp: parsePattern(String) -> optionsView; getValueType(char)/getValueClass(char) -> obj; isValueCode(char).
- convertOp: createValue(String,Class)/(String,Object), createNumber, createFile, createFiles, createURL, createDate,
  createClass, createObject, openFile, getConverter(Class,String), apply(Converter,String) (null converter -> badArgs),
  newTypeHandler(Map,Class,String) (map from [[TYPE,CONVERTER]...] in order, later wins).
- helpFormatterOp: builder: printWriter (true -> StringWriter captured, member "writer" added LAST), showDeprecated
  (Boolean or DEPRECATED_FORMAT), showSince; else new HelpFormatter(). PrintWriter-parameter calls run over a fresh
  StringWriter/PrintWriter (result: the text, or the error object); StringBuffer-parameter calls: fresh StringBuffer with
  the first string arg (null arg -> bad arguments), result = content, or the error object.
- helpOp: builder members in order comparator, helpAppendable (APPENDABLE/null; absent -> prints to System.out,
  "text" only when an appendable was given), optionFormatBuilder (calls on OptionFormatter.builder() or null),
  optionGroupSeparator, showSince; then get() (RuntimeException -> top-level error). Calls: printHelp(String,String,
  Options|Iterable,String,boolean), printOptions(Options|Iterable|TableDefinition), sort(Options|Iterable) (null arg ->
  null -> optViews(null) = []), toArgName(String), toSyntaxOptions(Options|Iterable|OptionGroup),
  getOptionFormatter(Option) -> formatterView, getSyntaxPrefix, setSyntaxPrefix, getTableDefinition(Iterable) -> tableView.
- optionFormatterOp: builder absent -> OptionFormatter.from(option); else builder() + calls + build(option); "copy" ->
  new OptionFormatter.Builder(f) + copyCalls + build(option); RuntimeException while building -> top-level error.
  toArgName(String) runs on the LAST builder or OptionFormatter.builder() when none.
- textHelpOp: ProbeAppendable over a StringBuilder (text always reported); calls incl. appendFormat(String,Object...)
  (arg[1] null -> bad arguments), indexOfWrap (STATIC TextHelpAppendable.indexOfWrap), makeColumnQueue ->
  a.columnQueue(s, style), adjustTableFormat -> tableView(a.adjust(t)), resize -> a.resizeBuilder(b, f).get().toString(),
  writeColumnQueues(List,List) (LinkedLists of strings, styles), getTextStyleBuilder() -> .get().toString().
- textStyleOp: styleBuilder(...).get(); getAlignment() -> name or null; pad(boolean,CharSequence) -> String.valueOf.
- ErrView for RequestError: name "RequestError". For exceptions: name = Java class name; message may be null.

## Corpus round 5: OPTIONS are a JSON array of CALL (list form), NOT one-key maps

The biggest protocol misunderstanding found in round 5: the OPTIONS member is "a JSON array of
CALL": ["addOption(String,String,boolean,String)", "a", "all", true, "A"] — NOT
{"addOption(...)": [...]}. The map form is a RequestError "bad member: call" in the reference too,
so corpora written with the map form compare error-vs-error and prove nothing about parsing.
 Likewise "properties" of PARSE is [[K,V]...], not an object. After rewriting the four corpus
generators to the list form (and dropping width 1 from the deprecated help formatter, where the
reference loops forever), 231+17+80 real differences appeared; ten were port bugs:

1. printOptions(TableDefinition) must dispatch on a table (columnTextStyles member) and print it,
   not run getTableDefinition on it.
2. List.get bounds: makeColumnQueues, writeColumnQueues and adjustTableFormat must throw
   java.lang.IndexOutOfBoundsException "Index i out of bounds for length n" (Java listGet), not
   silently read undefined and fail later (TypeError/NPE).
3. StringBuilder.append(CharSequence,int,int): message "Range [s, e) out of bounds for length n",
   and a null CharSequence is the text "null" whose range is appended. String.subSequence gives
   the same message but java.lang.StringIndexOutOfBoundsException. PrintStream also implements
   Appendable: append(char|CharSequence|CharSequence,int,int) (subSequence semantics).
4. TextStyle.UNSET_MAX_WIDTH must be a static member of the port's TextStyle class, as in Java;
   adjustTableFormat tests style.getMaxWidth() === UNSET_MAX_WIDTH.
5. Objects.equals/List.remove: the ARGUMENT'S equals is called (List.remove(o) does o.equals(e)),
   and a ported String has no equals method, so java/objects.js equals(a,b) handles strings,
   numbers and booleans by value and classes without an equals method by identity. requiredOpts
   holds String keys and OptionGroups mixed.
6. String.charAt throws StringIndexOutOfBoundsException "Index i out of bounds for length n";
   the Character converter (and Option.getId) must surface it, wrapped by TypeHandler as
   ParseException "java.lang.StringIndexOutOfBoundsException: Index ...".
7. printHelpWithUsage and printHelpAllUsage (autoUsage overloads) must forward to the *Usage
   variant of the overload they delegate to; forwarding to the plain variant silently prints
   "usage: app" without the option synopsis.
8. getOptionObject(String) must call the String overload (resolveOption first): it catches
   ParseException, prints "Exception found converting NAME to desired type: MESSAGE" on System.err
   (reported as the response member "stderr") and returns null.
9. ClassCastException is a java/ errors.js export; JClass.cast needs the value's class
   (java/numbers.js classOf maps JS strings to java.lang.String etc.), because getParsedOptionValues
   does clazz.cast(converter.apply(value)) → ParseException "java.lang.ClassCastException: Cannot
   cast java.lang.String to java.lang.Boolean" for types with the DEFAULT converter.
10. handleProperties/processProperties must test !cmd.hasOptionByName(option) (the String overload),
    or a property adds a second copy of an option the arguments already set.

## Bugs found by corpus3 round 1 (help package)

- writeColumnQueues(List,List) with more queues than styles: styles.get(i) → IndexOutOfBounds.
- indexOfWrap width < 1 → IllegalArgumentException "Width must be greater than 0".
- appendHeader level < 1 → IllegalArgumentException "level must be at least 1".

## Test-port session notes (rounds after the help package)

1. Option.equals compares ONLY longOption and option (Java Option.equals), so the deprecated
   handler receives the parse's clone and assertEquals still passes: compare with
   `handler[0].equals(opt)`, never assert.deepEqual (values differ).
2. CommandLine's OptionGroup queries delegate through the option NAME (String overload):
   getOptionValuesOfGroup → getOptionValuesByName(getSelected()), getParsedOptionValueOfGroup*
   → the ByName variants, hasOptionGroup → hasOptionByName(getSelected()). Passing the name to
   the Option overload silently returns null and skips handleDeprecated — a corpus-invisible bug
   the Java CommandLineTest caught.
3. CommandLine has a deprecated no-arg constructor: args/options default to [], handler to
   DEPRECATED_HANDLER. The port's constructor must handle undefined arguments.
4. Option.addValue throws UnsupportedOperationException ("not intended for client use"), so tests
   wanting values build them with a parse; getValue() is null when !hasArg().
5. Method-name conventions of the port (checked against the Java sources): Option-overloads keep
   the plain name (getOptionValue(option)), String overloads add ByName (getOptionValueByName),
   char overloads add Char (getOptionValueChar), group queries add OfGroup, the Option-properties
   pair is getOptionProperties(name)/getOptionPropertiesOf(option), the deprecated Parser's
   stop-at-non-option overload is parseWithStop, DefaultParser's is parseWithAction(options,
   properties, nonOptionAction, args).
6. index.js also exports the deprecated HelpFormatter's DEFAULT_WIDTH/LEFT_PAD/DESC_PAD/ARG_NAME
   constants and compareOptions (as compareOptionsByOption), plus DEFAULT_SYNTAX_PREFIX and
   DEFAULT_OPTION_GROUP_SEPARATOR from AbstractHelpFormatter, tableDefinition (help/
   table-definition.js `from`), textStyleBuilder and HelpAppendable's appendFormat/
   appendParagraphFormat. DEFAULT_SYNTAX_PREFIX exists in BOTH HelpFormatters: export it once.
7. Protocol facts (verified against the reference): top-level errors are
   {"error":{"name":"RequestError","message":...}} with messages "request must be an object",
   "malformed JSON", 'unknown op: "NAME"', "bad member: NAME", "bad arguments: SIGNATURE",
   "unknown method: SIGNATURE"; an error reported anywhere in a request (spec, call or query)
   makes the exit status 1, a response's errors live at results[].queries[].error or
   results[].error; helpFormatter uses "builder"/"calls" (never "new"/"then"), and
   printHelp(String,Options) takes [syntax, OPTIONS-array]; the writer member appears only with
   builder "printWriter": true; commandLine reports args/options/queries (+handled with the
   "collect" handler); options' getOption(String) is an OPTVIEW (longOpt is null for
   addOption(String,String), whose second argument is the DESCRIPTION).
8. OptionFormatter.getOpt() returns the opt WITH its prefix ("-a"), toSyntaxOption() the
   optional form ("[-a]"); PatternOptionBuilder pattern codes: : String, @ Object, % Number,
   > File, f Class, t URL, m File[], z Date, letters not a code are flags, and an unknown code
   character is IllegalArgumentException "Illegal option name 'X'.".
9. escapeHtml4 (commons-text) translates ONLY the mapped characters (basic, ISO 8859-1, HTML 4.0
   named); every other character passes through, so the Xhtml example leaves Arabic untouched
   but writes &aacute; for á. ESCAPE_APT is the LookupTranslator over \\ " * + |.
10. io.js StringWriter/PrintWriter have flush; PrintWriter.println flushes, so a stub writer needs
    a flush method (use the real StringWriter in tests). system.js exports out/err (PrintStream),
    setStreams(newOut, newErr) and lineSeparator; the PrintStream constructor takes a sink
    function. Tests capture System.out with setStreams and restore it in a finally block.

## Repository shape after the migration (final state)

1. The Java sources, the Maven build and the Java-only tooling are gone: pom.xml, src/main/java,
   src/main/javadoc, src/test/java, src/test/resources, src/assembly, src/conf,
   src/changes/release-notes.vm, src/site/resources/profile.jacoco. Kept as required:
   LICENSE.txt, NOTICE.txt, RELEASE-NOTES.txt, src/changes/changes.xml, src/site, src/media.
2. .gitignore is Node's (node_modules, npm logs, editors); .github/workflows/maven.yml became
   node.yml (Node matrix, node --check of the bin, node --test of the suite), codeql scans
   javascript (its Maven cache step removed), dependabot watches npm, the PR template and
   CONTRIBUTING.md say node --test, README.md documents the package, its import shape and the
   command (with the Node CI badge).
3. package.json: name commons-cli, type module, bin "commons-cli": ./bin/commons-cli.js,
   main/exports src/main/js/index.js, engines node >=22, files bin + src/main/js + the licence
   texts, scripts.test = node --test "src/test/js/**/*.test.mjs" (the glob MUST be quoted: a bare
   directory argument is not accepted by node --test in Node 22).
4. Protocol exit-status semantics confirmed by differential runs: ANY error reported anywhere in
   a request (spec build, call or query) makes the exit status 1; only a run whose every response
   is error-free exits 0. Test spawns must pass input as a UTF-8 Buffer with encoding:'buffer'
   (a string input with encoding:'buffer' is "Unknown encoding: buffer").
5. Fuzzing recipe that works offline: generate N random requests across the 13 ops, run both
   commands with TZ=UTC LANG=C LC_ALL=C on the same bytes, compare stdout, stderr and status
   byte-for-byte (latin1 decode), print only the first differing line pair. All 1500+ requests
   tried across the seeds were identical.
