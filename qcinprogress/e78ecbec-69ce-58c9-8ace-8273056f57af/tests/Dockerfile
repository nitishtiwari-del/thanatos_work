# Verifier image for commons-cli Java -> JavaScript (Harbor 0.24 separate verifier). Harbor builds it from tests/
# because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The first stages repeat environment/Dockerfile, so this image builds from public sources alone. Keep them in sync
# with environment/Dockerfile. The agent never runs here: Harbor uploads the agent's /workspace after the agent
# finishes ([[artifacts]]).

# Starting code: upstream commons-cli at the task's base commit. Only that commit is fetched, so later upstream history
# never reaches the agent; the checkout keeps its .git with the base commit as HEAD.
FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/apache/commons-cli.git
ARG COMMIT=d74613321325f6081fa0206c4ab608ab65d80e2e
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: the library at the base commit (it has no runtime dependencies: javac compiles
# src/main/java as it is) and the reference commons-cli command, the front end the instruction defines, compiled
# against it, source in /opt/reference/ReferenceCli.java. Both run on this stage's Java 25.
FROM public.ecr.aws/docker/library/eclipse-temurin:25-jdk@sha256:83f4a7fc27df94dcc7b8de04d14cbbba8da14406f921e966969c3b09000aa507 AS original
COPY --from=source /src/src/main/java /build/library
COPY --from=source /src/LICENSE.txt /src/NOTICE.txt /opt/reference/
COPY <<'REFERENCE_CLI_JAVA' /build/cli/org/apache/commons/cli/ReferenceCli.java
/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

/*
 * Reference command for the commons-cli JavaScript port: Apache Commons CLI at the task's base commit (1.11.0 RC1,
 * d74613321325f6081fa0206c4ab608ab65d80e2e) behind one command-line front end, run on Java 25 (Temurin 25.0.5+8) with
 * TZ=UTC, LANG=C (so the default locale is en_US and every charset is UTF-8) and -XX:-ShowCodeDetailsInExceptionMessages.
 * It is the specification of the `commons-cli` command.
 *
 * PROTOCOL
 *
 * The command takes no arguments. It reads all of standard input, decodes it as UTF-8 (malformed bytes become U+FFFD; a
 * byte order mark is kept as a character) and splits it at every "\n" into lines. Every line that is not empty is one
 * request: a JSON text (RFC 8259; white space is space, tab, CR and LF; duplicate member names keep the last value; JSON
 * strings may hold lone surrogates through backslash-u escapes). For each request, in order, it writes exactly one line to standard
 * output: the response, a JSON object, followed by "\n". The response JSON is ASCII only: strings escape '"' and '\' with
 * a backslash, U+0008, U+0009, U+000A, U+000C and U+000D as \b \t \n \f \r, and every other code unit below U+0020 or from
 * U+007F on as backslash, u and four lower-case hex digits (a lone surrogate is one such escape); numbers are integers
 * written in decimal; object members appear in the order this header gives. Nothing is written to standard error. The
 * exit status is 0 when no error was reported and 1 when at least one was, at the top level of a response or inline in a
 * result list (see ERRORS). Any command-line argument is a usage error: USAGE (below) on standard error, nothing on
 * standard output, exit status 2.
 *
 * A request is a JSON object with an "op" member naming one of the operations below; members not listed are ignored and
 * an absent member counts as absent, not as null. Every request starts from fresh objects; nothing but the static state
 * of the library (OptionBuilder, which every "optionBuilder" spec resets by creating its option) is shared between
 * requests.
 *
 * While a request is handled, System.out and System.err are UTF-8 PrintStreams into buffers (so an unpaired surrogate the
 * library prints becomes "?"). What the library printed there during the request appears in the response as members
 * "stdout" and "stderr" (the decoded text), each only when not empty, after every other member; on top-level error
 * responses too.
 *
 * VALUES IN REQUESTS (by the Java parameter type a call or spec member takes)
 *   String, CharSequence  a JSON string or null
 *   int                   a JSON number with an integral value in the int range (1.0 and 1e0 are 1)
 *   double                a JSON number
 *   boolean               true or false
 *   Boolean               true, false or null
 *   char                  a JSON string of exactly one UTF-16 code unit
 *   Class                 TYPE, see below, or null
 *   Converter             CONVERTER, see below, or null
 *   DeprecatedAttributes  DEPRECATED, see below, or null
 *   Option                OPTION, see below, or null
 *   OptionGroup           GROUP, see below, or null
 *   Options               OPTIONS, see below
 *   Iterable<Option>      a JSON array of OPTION (a fresh ArrayList)
 *   Collection            a JSON array of String values (an ArrayList), or null
 *   Supplier              null (the Supplier is null) or {"supplies": V}: a Supplier that returns V (an OBJECT, or a
 *                         JSON array of OBJECT for the Object[] overloads)
 *   Consumer<Option>      HANDLER, see below
 *   Comparator<Option>    COMPARATOR, see below
 *   Function<Option,String>  DEPRECATED_FORMAT, see below
 *   BiFunction<OptionFormatter,Boolean,String>  SYNTAX_FORMAT, see below
 *   Object                OBJECT, see below; Object[] takes a JSON array of OBJECT (an Object[]) or null, Object... a
 *                         JSON array of OBJECT
 *   TableDefinition       TABLE, see below
 *   TextStyle, TextStyle.Builder  STYLE, see below
 *   StringBuffer          a JSON string: the initial content of a fresh StringBuffer
 *   PrintWriter           no JSON argument at all: a fresh PrintWriter over a StringWriter (see RESULTS)
 * A parameter of type PrintWriter is never given in the arguments array; every other parameter is, in order.
 *
 *   OBJECT    null; a JSON string (a String); true or false (a Boolean); a JSON number: an Integer when its value is
 *             integral and in the int range, else a Long when integral and in [-2^63, 2^63), else a Double; or
 *             {"$type": NAME, "value": S}: NAME is one of java.lang.String, java.lang.Boolean, java.lang.Character (S is
 *             one code unit), java.lang.Byte, java.lang.Short, java.lang.Integer, java.lang.Long, java.lang.Float,
 *             java.lang.Double, java.math.BigInteger, java.math.BigDecimal, and the object is NAME.valueOf(S) (new
 *             BigInteger(S), new BigDecimal(S)); S that this rejects is a "bad value" RequestError.
 *   TYPE      the binary name of a class: java.lang.String, java.lang.Object, java.lang.Number, java.lang.Class,
 *             java.lang.CharSequence, java.lang.StringBuilder, java.lang.Boolean, java.lang.Character, java.lang.Byte,
 *             java.lang.Short, java.lang.Integer, java.lang.Long, java.lang.Float, java.lang.Double,
 *             java.math.BigInteger, java.math.BigDecimal, java.util.Date, java.io.File, [Ljava.io.File; (File[]),
 *             java.io.FileInputStream, java.nio.file.Path, java.net.URL.
 *   CONVERTER "DEFAULT", "NUMBER", "FILE", "PATH", "URL", "DATE", "CLASS", "OBJECT" (the Converter constants), or
 *             {"type": TYPE}: TypeHandler.getDefault().getConverter(TYPE).
 *   DEPRECATED {"description": S, "since": S, "forRemoval": B}: DeprecatedAttributes.builder() with setDescription,
 *             setForRemoval and setSince called, in that order, for the members present, then get().
 *   HANDLER   "default" (CommandLine.Builder's default handler, which prints the option's deprecation text to
 *             System.out), null, or "collect": a handler that appends option.getKey() to a list reported as "handled".
 *   COMPARATOR  "DEFAULT" (AbstractHelpFormatter.DEFAULT_COMPARATOR), "REVERSED" (DEFAULT_COMPARATOR.reversed()),
 *             "NONE" (every pair compares equal) or null.
 *   DEPRECATED_FORMAT  "SIMPLE_DEPRECATED_FORMAT", "COMPLEX_DEPRECATED_FORMAT", "NO_DEPRECATED_FORMAT" (the
 *             OptionFormatter constants), "DESCRIPTION_AND_ATTRIBUTES" (o -> String.format("%s [%s]",
 *             HelpFormatter.getDescription(o), o.getDeprecated())) or null.
 *   SYNTAX_FORMAT  null or "BOTH_OPT": (f, required) -> (required ? "" : "?") + f.getBothOpt() + f.getArgName().
 *   STYLE     {"textStyle": STYLE, "alignment": "LEFT"|"CENTER"|"RIGHT", "leftPad": I, "indent": I, "scalable": B,
 *             "minWidth": I, "maxWidth": I}: TextStyle.builder() with setTextStyle(textStyle.get()), setAlignment,
 *             setLeftPad, setIndent, setScalable, setMinWidth and setMaxWidth called, in that order, for the members
 *             present (alignment may be null); a TextStyle parameter gets the builder's get().
 *   TABLE     {"caption": S, "styles": [STYLE...], "headers": [S...], "rows": [[S...]...]}: TableDefinition.from(caption,
 *             styles, headers, rows), each list an ArrayList; caption may be null or absent (null).
 *
 * SPECS (objects built for a request; a spec member of the wrong JSON type is a RequestError)
 *   OPTION  one of
 *     {"new": [opt, desc]} | {"new": [opt, hasArg, desc]} | {"new": [opt, longOpt, hasArg, desc]}  the Option
 *             constructors (String,String), (String,boolean,String), (String,String,boolean,String);
 *     {"builder": [CALL...], "of": S, "terminal": "get"|"build"}  Option.builder(of) (Option.builder() when "of" is
 *             absent), the calls on the Option.Builder, then get() or build() (default "get"). Builder calls:
 *             argName(String), converter(Converter), deprecated(), deprecated(DeprecatedAttributes), desc(String),
 *             hasArg(), hasArg(boolean), hasArgs(), longOpt(String), numberOfArgs(int), option(String),
 *             optionalArg(boolean), required(), required(boolean), since(String), type(Class), valueSeparator(),
 *             valueSeparator(char);
 *     {"optionBuilder": [CALL...], "create": absent | S | {"char": C}}  the static OptionBuilder calls hasArg(),
 *             hasArg(boolean), hasArgs(), hasArgs(int), hasOptionalArg(), hasOptionalArgs(), hasOptionalArgs(int),
 *             isRequired(), isRequired(boolean), withArgName(String), withDescription(String), withLongOpt(String),
 *             withType(Class), withValueSeparator(), withValueSeparator(char), then OptionBuilder.create() (absent),
 *             create(String) or create(char). Every call of the list is checked before the first is made;
 *     {"ref": ID}  the Option registered under ID earlier in the same request (a RequestError if there is none);
 *   with, except for "ref", optional "then": [CALL...] (Option setters made on the new option: setArgName(String),
 *   setArgs(int), setConverter(Converter), setDescription(String), setLongOpt(String), setOptionalArg(boolean),
 *   setRequired(boolean), setType(Class), setValueSeparator(char)) and optional "id": ID (a string) that registers the
 *   option. OPTION specs are built when they are reached, in document order.
 *   GROUP   {"id": ID, "calls": [CALL...]}: new OptionGroup(), then addOption(Option), setRequired(boolean),
 *           setSelected(Option) calls; or {"ref": ID} for a group registered earlier. IDs of options and groups share
 *           one namespace per request.
 *   OPTIONS a JSON array of CALL: new Options(), then addOption(Option), addOption(String,String),
 *           addOption(String,boolean,String), addOption(String,String,boolean,String), addOptionGroup(OptionGroup),
 *           addOptions(Options), addRequiredOption(String,String,boolean,String) calls; or {"pattern": S}:
 *           PatternOptionBuilder.parsePattern(S).
 *   CALL    a JSON array [SIGNATURE, ARG...]: SIGNATURE is the Java method name and parameter types exactly as written
 *           in this header (for example "getOptionValue(String,Supplier)"); a signature not listed for the object is
 *           "unknown method: SIGNATURE"; arguments of the wrong number or JSON type are "bad arguments: SIGNATURE".
 *   An exception thrown while a spec is built makes the whole request an error response.
 *
 * OPERATIONS (each "calls"/"queries" list runs in order on the same objects; RESULTS below)
 *   {"op":"parse","parser":P,"options":OPTIONS,"parses":[PARSE...]}
 *     P is "DefaultParser" (the default), "PosixParser", "GnuParser" or "BasicParser". A DefaultParser is new
 *     DefaultParser(), new DefaultParser(allowPartialMatching) when the request has "allowPartialMatching": B, or, when
 *     it has "builder": {"allowPartialMatching": B, "stripLeadingAndTrailingQuotes": Boolean, "deprecatedHandler":
 *     HANDLER}, DefaultParser.builder() with those setters called, in that order, for the members present, then get().
 *     One parser and one Options object serve every PARSE in turn, so state they keep carries over.
 *     PARSE = {"args": [String...] | null, "properties": [[K, V]...] | null, "stopAtNonOption": B,
 *              "nonOptionAction": "IGNORE"|"SKIP"|"STOP"|"THROW"|null, "queries": [CALL...]}.
 *       "properties" is a new java.util.Properties filled with setProperty(K, V) in order (K and V strings).
 *       With "nonOptionAction" present (DefaultParser only): parse(Options, Properties, NonOptionAction, String...);
 *       otherwise parse(Options, String[]), parse(Options, String[], boolean), parse(Options, String[], Properties) or
 *       parse(Options, String[], Properties, boolean) by which of "properties" and "stopAtNonOption" are present.
 *       Result: {"args": getArgList(), "options": [OPT...] (getOptions(), as {"opt","longOpt","values"}),
 *       "queries": [RESULT...], "handled": [key...]} ("handled" only with a "collect" handler: the keys it received
 *       since this PARSE began), or {"error": ERR} when parse threw (queries are then not run).
 *       CommandLine queries: getArgList(), getArgs(), getOptions(), iterator() (the options in iteration order),
 *       hasOption(char), hasOption(String), hasOption(Option), hasOption(OptionGroup), getOptionValue(char),
 *       getOptionValue(String), getOptionValue(Option), getOptionValue(OptionGroup), getOptionValue(char,String),
 *       getOptionValue(String,String), getOptionValue(Option,String), getOptionValue(OptionGroup,String),
 *       getOptionValue(char,Supplier), getOptionValue(String,Supplier), getOptionValue(Option,Supplier),
 *       getOptionValue(OptionGroup,Supplier), getOptionValues(char), getOptionValues(String), getOptionValues(Option),
 *       getOptionValues(OptionGroup), getOptionCount(char), getOptionCount(String), getOptionCount(Option),
 *       getOptionObject(char), getOptionObject(String), getOptionProperties(String), getOptionProperties(Option),
 *       getParsedOptionValue(char), getParsedOptionValue(String), getParsedOptionValue(Option),
 *       getParsedOptionValue(OptionGroup), getParsedOptionValue(X,Object), getParsedOptionValue(X,Supplier),
 *       getParsedOptionValues(char), getParsedOptionValues(String), getParsedOptionValues(Option),
 *       getParsedOptionValues(OptionGroup), getParsedOptionValues(X,Object[]), getParsedOptionValues(X,Supplier),
 *       for X each of char, String, Option, OptionGroup.
 *   {"op":"commandLine","builder":[CALL...],"terminal":"get"|"build","queries":[CALL...]}
 *     CommandLine.builder() with addArg(String), addOption(Option), setDeprecatedHandler(Consumer) calls, then get() or
 *     build() (default "get"); result {"args","options","queries","handled"} as for a PARSE.
 *   {"op":"option","option":OPTION,"calls":[CALL...]}  -> {"results":[RESULT...]}
 *     addValue(String), clone(), equals(Option), equals(String), getArgName(), getArgs(), getConverter(String) (the
 *     option's getConverter() applied to the string), getDeprecated(), getDescription(), getId(), getKey(),
 *     getLongOpt(), getOpt(), getSince(), getType(), getValue(), getValue(int), getValue(String), getValueSeparator(),
 *     getValues(), getValuesList(), hasArg(), hasArgName(), hasArgs(), hasLongOpt(), hasOptionalArg(),
 *     hasValueSeparator(), hashCode(), isDeprecated(), isRequired(), toString(), and the "then" setters.
 *   {"op":"options","options":OPTIONS,"calls":[CALL...]}  -> {"results":[...]}
 *     the OPTIONS calls, getMatchingOptions(String), getOption(String), getOptionGroup(Option), getOptions(),
 *     getRequiredOptions(), hasLongOption(String), hasOption(String), hasShortOption(String), toString().
 *   {"op":"group","group":GROUP,"calls":[CALL...]}  -> {"results":[...]}
 *     addOption(Option), getNames(), getOptions(), getSelected(), isRequired(), isSelected(), setRequired(boolean),
 *     setSelected(Option), toString().
 *   {"op":"pattern","calls":[CALL...]}  -> {"results":[...]}
 *     parsePattern(String) (-> OPTIONSVIEW), getValueType(char), getValueClass(char), isValueCode(char).
 *   {"op":"convert","calls":[CALL...]}  -> {"results":[...]}   TypeHandler and Converter:
 *     createValue(String,Class), createValue(String,Object) (the deprecated overload, given a TYPE),
 *     createNumber(String), createFile(String), createFiles(String), createURL(String), createDate(String),
 *     createClass(String), createObject(String), openFile(String), getConverter(Class,String)
 *     (TypeHandler.getDefault().getConverter(Class).apply(String)), apply(Converter,String) (the converter applied),
 *     newTypeHandler(Map,Class,String) (new TypeHandler(map).getConverter(Class).apply(String), where the map is a
 *     JSON array of [TYPE, CONVERTER] pairs put into a new HashMap in order).
 *   {"op":"helpFormatter","builder":B,"calls":[CALL...]}  -> {"results":[...],"writer":S}
 *     the deprecated org.apache.commons.cli.HelpFormatter: new HelpFormatter() when "builder" is absent, else
 *     HelpFormatter.builder() with, for the members of B present and in this order, setPrintWriter (when "printWriter"
 *     is true: a PrintWriter over a StringWriter whose final content is the response's "writer" member),
 *     setShowDeprecated(boolean) or setShowDeprecated(Function) ("showDeprecated": B or DEPRECATED_FORMAT) and
 *     setShowSince(boolean) ("showSince": B), then get(). Calls: printHelp(String,Options),
 *     printHelp(String,Options,boolean), printHelp(String,String,Options,String),
 *     printHelp(String,String,Options,String,boolean), printHelp(int,String,String,Options,String),
 *     printHelp(int,String,String,Options,String,boolean), printHelp(PrintWriter,int,String,String,Options,int,int,String),
 *     printHelp(PrintWriter,int,String,String,Options,int,int,String,boolean), printOptions(PrintWriter,int,Options,int,int),
 *     printUsage(PrintWriter,int,String), printUsage(PrintWriter,int,String,Options), printWrapped(PrintWriter,int,int,String),
 *     printWrapped(PrintWriter,int,String), renderOptions(StringBuffer,int,Options,int,int),
 *     renderWrappedText(StringBuffer,int,int,String), findWrapPos(String,int,int), rtrim(String), createPadding(int),
 *     getDescription(Option), getArgName(), getDescPadding(), getLeftPadding(), getLongOptPrefix(),
 *     getLongOptSeparator(), getNewLine(), getOptPrefix(), getSyntaxPrefix(), getWidth(), getOptionComparator()
 *     (-> null when it is null, else true), setArgName(String), setDescPadding(int), setLeftPadding(int),
 *     setLongOptPrefix(String), setLongOptSeparator(String), setNewLine(String), setOptPrefix(String),
 *     setSyntaxPrefix(String), setWidth(int), setOptionComparator(Comparator).
 *   {"op":"help","builder":B,"calls":[CALL...]}  -> {"results":[...],"text":S}
 *     org.apache.commons.cli.help.HelpFormatter.builder() with, for the members of B present and in this order,
 *     setComparator(Comparator) ("comparator"), setHelpAppendable ("helpAppendable": APPENDABLE or null),
 *     setOptionFormatBuilder ("optionFormatBuilder": [CALL...] made on OptionFormatter.builder(), or null),
 *     setOptionGroupSeparator(String) ("optionGroupSeparator"), setShowSince(boolean) ("showSince"), then get().
 *     APPENDABLE = {"maxWidth": I, "leftPad": I, "indent": I}: a TextHelpAppendable over a new StringBuilder with
 *     setMaxWidth, setLeftPad, setIndent called, in that order, for the members present; its final content is "text"
 *     (absent when no APPENDABLE was given: the formatter then prints to System.out).
 *     Calls: printHelp(String,String,Options,String,boolean), printHelp(String,String,Iterable,String,boolean),
 *     printOptions(Options), printOptions(Iterable), printOptions(TableDefinition), sort(Options), sort(Iterable),
 *     toArgName(String), toSyntaxOptions(Options), toSyntaxOptions(Iterable), toSyntaxOptions(OptionGroup),
 *     getOptionFormatter(Option), getSyntaxPrefix(), setSyntaxPrefix(String), getTableDefinition(Iterable).
 *   {"op":"optionFormatter","option":OPTION,"builder":[CALL...],"copy":[CALL...],"calls":[CALL...]}
 *     -> {"results":[...]}. The formatter is OptionFormatter.from(option) when "builder" is absent, else
 *     OptionFormatter.builder() with the builder calls, then build(option); with "copy" present, a new
 *     OptionFormatter.Builder(formatter) gets the copy calls and builds the formatter the calls use. Builder calls:
 *     setArgumentNameDelimiters(String,String), setDefaultArgName(String), setDeprecatedFormatFunction(Function),
 *     setLongOptPrefix(String), setOptArgSeparator(String), setOptionalDelimiters(String,String),
 *     setOptPrefix(String), setOptSeparator(String), setSyntaxFormatFunction(BiFunction). Calls: getArgName(),
 *     getBothOpt(), getDescription(), getLongOpt(), getOpt(), getSince(), isRequired(), toOptional(String),
 *     toSyntaxOption(), toSyntaxOption(boolean), toArgName(String) (on the last builder, or on
 *     OptionFormatter.builder() when there is none).
 *   {"op":"textHelp","appendable":APPENDABLE,"calls":[CALL...]}  -> {"results":[...],"text":S}
 *     a TextHelpAppendable as for "help" (an absent "appendable" is {}). Calls: appendHeader(int,CharSequence),
 *     appendList(boolean,Collection), appendParagraph(CharSequence), appendTable(TableDefinition),
 *     appendTitle(CharSequence), appendFormat(String,Object...), appendParagraphFormat(String,Object...),
 *     printWrapped(String), printWrapped(String,TextStyle), append(char), append(CharSequence),
 *     append(CharSequence,int,int), getIndent(), getLeftPad(), getMaxWidth(), setIndent(int), setLeftPad(int),
 *     setMaxWidth(int), getTextStyleBuilder(), indexOfWrap(CharSequence,int,int), makeColumnQueue(CharSequence,TextStyle),
 *     adjustTableFormat(TableDefinition), resize(TextStyle.Builder,double), writeColumnQueues(List,List) (a JSON array
 *     of arrays of strings, each a LinkedList, and a JSON array of STYLE).
 *   {"op":"textStyle","style":STYLE,"calls":[CALL...]}  -> {"results":[...]}
 *     on the built TextStyle: getAlignment(), getIndent(), getLeftPad(), getMaxWidth(), getMinWidth(), isScalable(),
 *     pad(boolean,CharSequence), toString().
 *
 * RESULTS (by the Java return type)
 *   void, and methods returning the object itself (builders, Options.addOption...)  null
 *   boolean, int  a JSON boolean or number; char  a one-code-unit string; String, CharSequence  a string or null
 *   String[], List<String>, Collection<String>, Queue<String>  an array of strings (or null)
 *   Option  OPTVIEW or null: {"opt","longOpt","argName","description","args" (getArgs()),"optionalArg","required",
 *           "type" (String.valueOf(getType())),"valueSeparator" (getValueSeparator() as a one-unit string),"since",
 *           "deprecated" (DEPVIEW or null),"values" (getValuesList()),"string" (toString())}
 *   Option[], Collection<Option>, List<Option>  an array of OPTVIEW
 *   OptionGroup  GROUPVIEW or null: {"names" (getNames()),"required","selected","string" (toString())}
 *   List<?> getRequiredOptions()  an array of strings and GROUPVIEWs
 *   DeprecatedAttributes  DEPVIEW or null: {"description","since","forRemoval","string" (toString())}
 *   Object  OBJ: null, {"class": getClass().getName(), "items": [OBJ...]} for an array, else
 *           {"class": getClass().getName(), "string": String.valueOf(object)}
 *   Options (parsePattern)  OPTIONSVIEW: {"options": [OPTVIEW...] (getOptions()), "required": getRequiredOptions(),
 *           "string": toString()}
 *   OptionFormatter  {"opt","longOpt","bothOpt","argName","description","since","required","syntax"
 *           (toSyntaxOption())}
 *   TableDefinition  {"caption","styles": [STYLEVIEW...],"headers","rows"};  TextStyle, TextStyle.Builder  STYLEVIEW:
 *           the TextStyle's toString() (a Builder's get()); TextStyle.Alignment  its name
 *   a call with a PrintWriter parameter  the text written to that PrintWriter during the call (flushed);
 *   a call with a StringBuffer parameter  that StringBuffer's content after the call
 *   If a call throws, its RESULT is {"error": ERR}. CommandLine and Option iteration results describe the objects
 *   after the call.
 *
 * ERRORS
 *   ERR = {"name": NAME, "message": MESSAGE} plus, for the exceptions of org.apache.commons.cli: "option" (String) for
 *   UnrecognizedOptionException and AmbiguousOptionException (getOption()), "matchingOptions" for
 *   AmbiguousOptionException, "option" (the option's key or null) for MissingArgumentException and
 *   AlreadySelectedException, "group" (GROUPVIEW or null) for AlreadySelectedException, "missingOptions" (strings and
 *   GROUPVIEWs, or null) for MissingOptionException. NAME is the binary class name of the exception
 *   (getClass().getName(), for example "org.apache.commons.cli.MissingOptionException" or
 *   "java.lang.NumberFormatException"); MESSAGE is getMessage(), null when there is none. Messages are those of
 *   Java 25: in particular a NullPointerException the JVM raises itself has a null message (the reference runs with
 *   -XX:-ShowCodeDetailsInExceptionMessages).
 *   A top-level error response is {"error": ERR} (plus "stdout"/"stderr"). It is given for a line that is not JSON
 *   (RequestError "malformed JSON"), a request that is not an object ("request must be an object"), an unknown op
 *   ("unknown op: " + the op value written as JSON, "undefined" when absent), a request that breaks the grammar above
 *   ("unknown method: SIGNATURE", "bad arguments: SIGNATURE", "bad member: NAME" for a member of the wrong JSON type or
 *   an invalid TYPE, CONVERTER, HANDLER, COMPARATOR, DEPRECATED_FORMAT, SYNTAX_FORMAT, STYLE alignment, parser or
 *   nonOptionAction name, "bad ref: ID" for an unknown or wrong-kind ref, "bad value" for an OBJECT
 *   {"$type"} whose value is rejected), and for an exception thrown while specs are built. RequestError is the NAME of
 *   the front end's own errors. A RequestError aborts the request where it is found, so results computed before it are
 *   not reported.
 *
 * NOT PART OF THE CONTRACT: anything that depends on the classes of the Java runtime or on the file system (the
 * conversions to java.lang.Class, java.lang.Object and java.io.FileInputStream: Converter.CLASS and OBJECT,
 * TypeHandler.createClass, createObject and openFile, and TYPE values Class, Object and FileInputStream given to
 * conversions), hash-ordered collections whose order depends on identity hash codes (Options.addOptions of Options
 * holding more than one required OptionGroup), anything that does not finish within seconds (an old HelpFormatter
 * wrapping width of 1 with text left to wrap; a TextHelpAppendable width of 1), and errors the JVM raises for lack of
 * memory or stack.
 */
package org.apache.commons.cli;

import java.io.ByteArrayOutputStream;
import java.io.FileDescriptor;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.OutputStream;
import java.io.PrintStream;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.lang.reflect.Array;
import java.math.BigDecimal;
import java.math.BigInteger;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Collection;
import java.util.Comparator;
import java.util.HashMap;
import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.LinkedList;
import java.util.List;
import java.util.Map;
import java.util.Properties;
import java.util.Queue;
import java.util.function.BiFunction;
import java.util.function.Consumer;
import java.util.function.Function;
import java.util.function.Supplier;

import org.apache.commons.cli.help.AbstractHelpFormatter;
import org.apache.commons.cli.help.OptionFormatter;
import org.apache.commons.cli.help.TableDefinition;
import org.apache.commons.cli.help.TextHelpAppendable;
import org.apache.commons.cli.help.TextStyle;

public final class ReferenceCli {

    static final String USAGE = "usage: commons-cli < requests.jsonl\n"
        + "\n"
        + "Reads one JSON request per line on standard input and writes one JSON response per line.\n"
        + "Operations: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help,\n"
        + "            optionFormatter, textHelp, textStyle.\n";

    /** The front end's own errors. */
    static final class RequestError extends RuntimeException {
        private static final long serialVersionUID = 1L;

        RequestError(final String message) {
            super(message);
        }
    }

    /** A TextHelpAppendable whose protected members the front end may call. */
    static final class ProbeAppendable extends TextHelpAppendable {
        ProbeAppendable(final Appendable output) {
            super(output);
        }

        TableDefinition adjust(final TableDefinition table) {
            return adjustTableFormat(table);
        }

        Queue<String> columnQueue(final CharSequence text, final TextStyle style) {
            return makeColumnQueue(text, style);
        }

        TextStyle.Builder resizeBuilder(final TextStyle.Builder builder, final double fraction) {
            return resize(builder, fraction);
        }

        void writeQueues(final List<Queue<String>> queues, final List<TextStyle> styles) throws IOException {
            writeColumnQueues(queues, styles);
        }
    }

    // ------------------------------------------------------------------ JSON

    static final class JsonReader {
        private final String s;
        private int i;

        JsonReader(final String s) {
            this.s = s;
        }

        static Object read(final String s) {
            final JsonReader r = new JsonReader(s);
            r.ws();
            final Object v = r.value();
            r.ws();
            if (r.i != s.length()) {
                throw new RequestError("malformed JSON");
            }
            return v;
        }

        private RequestError bad() {
            return new RequestError("malformed JSON");
        }

        private void ws() {
            while (i < s.length()) {
                final char c = s.charAt(i);
                if (c != ' ' && c != '\t' && c != '\n' && c != '\r') {
                    break;
                }
                i++;
            }
        }

        private Object value() {
            if (i >= s.length()) {
                throw bad();
            }
            final char c = s.charAt(i);
            switch (c) {
            case '{': {
                i++;
                final Map<String, Object> m = new LinkedHashMap<>();
                ws();
                if (peek() == '}') {
                    i++;
                    return m;
                }
                while (true) {
                    ws();
                    if (peek() != '"') {
                        throw bad();
                    }
                    final String k = string();
                    ws();
                    if (peek() != ':') {
                        throw bad();
                    }
                    i++;
                    ws();
                    m.put(k, value());
                    ws();
                    final char d = peek();
                    i++;
                    if (d == '}') {
                        return m;
                    }
                    if (d != ',') {
                        throw bad();
                    }
                }
            }
            case '[': {
                i++;
                final List<Object> l = new ArrayList<>();
                ws();
                if (peek() == ']') {
                    i++;
                    return l;
                }
                while (true) {
                    ws();
                    l.add(value());
                    ws();
                    final char d = peek();
                    i++;
                    if (d == ']') {
                        return l;
                    }
                    if (d != ',') {
                        throw bad();
                    }
                }
            }
            case '"':
                return string();
            case 't':
                literal("true");
                return Boolean.TRUE;
            case 'f':
                literal("false");
                return Boolean.FALSE;
            case 'n':
                literal("null");
                return null;
            default:
                return number();
            }
        }

        private char peek() {
            if (i >= s.length()) {
                throw bad();
            }
            return s.charAt(i);
        }

        private void literal(final String word) {
            if (!s.startsWith(word, i)) {
                throw bad();
            }
            i += word.length();
        }

        private boolean digit(final int at) {
            return at < s.length() && s.charAt(at) >= '0' && s.charAt(at) <= '9';
        }

        private Object number() {
            final int start = i;
            if (i < s.length() && s.charAt(i) == '-') {
                i++;
            }
            if (!digit(i)) {
                throw bad();
            }
            if (s.charAt(i) == '0') {
                i++;
            } else {
                while (digit(i)) {
                    i++;
                }
            }
            if (i < s.length() && s.charAt(i) == '.') {
                i++;
                if (!digit(i)) {
                    throw bad();
                }
                while (digit(i)) {
                    i++;
                }
            }
            if (i < s.length() && (s.charAt(i) == 'e' || s.charAt(i) == 'E')) {
                i++;
                if (i < s.length() && (s.charAt(i) == '+' || s.charAt(i) == '-')) {
                    i++;
                }
                if (!digit(i)) {
                    throw bad();
                }
                while (digit(i)) {
                    i++;
                }
            }
            return Double.valueOf(Double.parseDouble(s.substring(start, i)));
        }

        private String string() {
            i++;
            final StringBuilder b = new StringBuilder();
            while (true) {
                if (i >= s.length()) {
                    throw bad();
                }
                final char c = s.charAt(i++);
                if (c == '"') {
                    return b.toString();
                }
                if (c < 0x20) {
                    throw bad();
                }
                if (c != '\\') {
                    b.append(c);
                    continue;
                }
                if (i >= s.length()) {
                    throw bad();
                }
                final char e = s.charAt(i++);
                switch (e) {
                case '"':
                case '\\':
                case '/':
                    b.append(e);
                    break;
                case 'b':
                    b.append('\b');
                    break;
                case 'f':
                    b.append('\f');
                    break;
                case 'n':
                    b.append('\n');
                    break;
                case 'r':
                    b.append('\r');
                    break;
                case 't':
                    b.append('\t');
                    break;
                case 'u': {
                    if (i + 4 > s.length()) {
                        throw bad();
                    }
                    int v = 0;
                    for (int k = 0; k < 4; k++) {
                        final int h = Character.digit(s.charAt(i + k), 16);
                        if (h < 0 || s.charAt(i + k) > 'f') {
                            throw bad();
                        }
                        v = v * 16 + h;
                    }
                    i += 4;
                    b.append((char) v);
                    break;
                }
                default:
                    throw bad();
                }
            }
        }
    }

    static void writeJson(final StringBuilder sb, final Object v) {
        if (v == null) {
            sb.append("null");
        } else if (v instanceof Boolean || v instanceof Integer || v instanceof Long) {
            sb.append(v);
        } else if (v instanceof String) {
            quote(sb, (String) v);
        } else if (v instanceof Map) {
            sb.append('{');
            boolean first = true;
            for (final Map.Entry<?, ?> e : ((Map<?, ?>) v).entrySet()) {
                if (!first) {
                    sb.append(',');
                }
                first = false;
                quote(sb, (String) e.getKey());
                sb.append(':');
                writeJson(sb, e.getValue());
            }
            sb.append('}');
        } else if (v instanceof List) {
            sb.append('[');
            boolean first = true;
            for (final Object o : (List<?>) v) {
                if (!first) {
                    sb.append(',');
                }
                first = false;
                writeJson(sb, o);
            }
            sb.append(']');
        } else if (v instanceof Double) {
            sb.append(v);
        } else {
            throw new IllegalStateException("cannot write " + v.getClass());
        }
    }

    static void quote(final StringBuilder sb, final String s) {
        sb.append('"');
        for (int i = 0; i < s.length(); i++) {
            final char c = s.charAt(i);
            switch (c) {
            case '"':
                sb.append("\\\"");
                break;
            case '\\':
                sb.append("\\\\");
                break;
            case '\b':
                sb.append("\\b");
                break;
            case '\t':
                sb.append("\\t");
                break;
            case '\n':
                sb.append("\\n");
                break;
            case '\f':
                sb.append("\\f");
                break;
            case '\r':
                sb.append("\\r");
                break;
            default:
                if (c < 0x20 || c >= 0x7f) {
                    sb.append(String.format("\\u%04x", (int) c));
                } else {
                    sb.append(c);
                }
            }
        }
        sb.append('"');
    }

    static String toJson(final Object v) {
        final StringBuilder sb = new StringBuilder();
        writeJson(sb, v);
        return sb.toString();
    }

    // ------------------------------------------------------------------ request values

    @SuppressWarnings("unchecked")
    static Map<String, Object> map(final Object v, final String member) {
        if (!(v instanceof Map)) {
            throw new RequestError("bad member: " + member);
        }
        return (Map<String, Object>) v;
    }

    @SuppressWarnings("unchecked")
    static List<Object> list(final Object v, final String member) {
        if (!(v instanceof List)) {
            throw new RequestError("bad member: " + member);
        }
        return (List<Object>) v;
    }

    static String str(final Object v, final String member) {
        if (v != null && !(v instanceof String)) {
            throw new RequestError("bad member: " + member);
        }
        return (String) v;
    }

    static boolean bool(final Object v, final String member) {
        if (!(v instanceof Boolean)) {
            throw new RequestError("bad member: " + member);
        }
        return (Boolean) v;
    }

    static int integer(final Object v, final String member) {
        if (!(v instanceof Double)) {
            throw new RequestError("bad member: " + member);
        }
        final double d = (Double) v;
        if (d != Math.rint(d) || d < Integer.MIN_VALUE || d > Integer.MAX_VALUE) {
            throw new RequestError("bad member: " + member);
        }
        return (int) d;
    }

    static List<String> strings(final Object v, final String member) {
        final List<String> out = new ArrayList<>();
        for (final Object o : list(v, member)) {
            out.add(str(o, member));
        }
        return out;
    }

    // ------------------------------------------------------------------ one request

    static final class Request {
        final Map<String, Object> refs = new HashMap<>();
        boolean failed;
        List<String> handled;

        // ---------------------------------------------------- calls

        /** One CALL: its signature and arguments, checked. */
        final class Call {
            final String sig;
            final List<Object> args;

            Call(final Object raw) {
                final List<Object> l = list(raw, "call");
                if (l.isEmpty() || !(l.get(0) instanceof String)) {
                    throw new RequestError("bad member: call");
                }
                sig = (String) l.get(0);
                args = l.subList(1, l.size());
            }

            RequestError unknown() {
                return new RequestError("unknown method: " + sig);
            }

            RequestError badArgs() {
                return new RequestError("bad arguments: " + sig);
            }

            void arity(final int n) {
                if (args.size() != n) {
                    throw badArgs();
                }
            }

            Object arg(final int i) {
                return args.get(i);
            }

            String s(final int i) {
                final Object v = args.get(i);
                if (v != null && !(v instanceof String)) {
                    throw badArgs();
                }
                return (String) v;
            }

            int i(final int i) {
                final Object v = args.get(i);
                if (!(v instanceof Double)) {
                    throw badArgs();
                }
                final double d = (Double) v;
                if (d != Math.rint(d) || d < Integer.MIN_VALUE || d > Integer.MAX_VALUE) {
                    throw badArgs();
                }
                return (int) d;
            }

            double d(final int i) {
                final Object v = args.get(i);
                if (!(v instanceof Double)) {
                    throw badArgs();
                }
                return (Double) v;
            }

            boolean b(final int i) {
                final Object v = args.get(i);
                if (!(v instanceof Boolean)) {
                    throw badArgs();
                }
                return (Boolean) v;
            }

            char c(final int i) {
                final Object v = args.get(i);
                if (!(v instanceof String) || ((String) v).length() != 1) {
                    throw badArgs();
                }
                return ((String) v).charAt(0);
            }

            List<String> strs(final int i) {
                final Object v = args.get(i);
                if (!(v instanceof List)) {
                    throw badArgs();
                }
                final List<String> out = new ArrayList<>();
                for (final Object o : (List<?>) v) {
                    if (o != null && !(o instanceof String)) {
                        throw badArgs();
                    }
                    out.add((String) o);
                }
                return out;
            }
        }

        List<Object> listArg(final Object v, final Call c) {
            if (!(v instanceof List)) {
                throw c.badArgs();
            }
            @SuppressWarnings("unchecked")
            final List<Object> l = (List<Object>) v;
            return l;
        }

        List<Call> calls(final Object raw, final String member) {
            final List<Call> out = new ArrayList<>();
            for (final Object o : list(raw, member)) {
                out.add(new Call(o));
            }
            return out;
        }

        // ---------------------------------------------------- named values

        Class<?> type(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if (!(v instanceof String)) {
                throw new RequestError(err);
            }
            switch ((String) v) {
            case "java.lang.String":
                return String.class;
            case "java.lang.Object":
                return Object.class;
            case "java.lang.Number":
                return Number.class;
            case "java.lang.Class":
                return Class.class;
            case "java.lang.CharSequence":
                return CharSequence.class;
            case "java.lang.StringBuilder":
                return StringBuilder.class;
            case "java.lang.Boolean":
                return Boolean.class;
            case "java.lang.Character":
                return Character.class;
            case "java.lang.Byte":
                return Byte.class;
            case "java.lang.Short":
                return Short.class;
            case "java.lang.Integer":
                return Integer.class;
            case "java.lang.Long":
                return Long.class;
            case "java.lang.Float":
                return Float.class;
            case "java.lang.Double":
                return Double.class;
            case "java.math.BigInteger":
                return BigInteger.class;
            case "java.math.BigDecimal":
                return BigDecimal.class;
            case "java.util.Date":
                return java.util.Date.class;
            case "java.io.File":
                return java.io.File.class;
            case "[Ljava.io.File;":
                return java.io.File[].class;
            case "java.io.FileInputStream":
                return java.io.FileInputStream.class;
            case "java.nio.file.Path":
                return java.nio.file.Path.class;
            case "java.net.URL":
                return java.net.URL.class;
            default:
                throw new RequestError(err);
            }
        }

        Converter<?, ?> converter(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if (v instanceof Map) {
                final Map<?, ?> m = (Map<?, ?>) v;
                if (!m.containsKey("type") || m.get("type") == null) {
                    throw new RequestError(err);
                }
                return TypeHandler.getDefault().getConverter(type(m.get("type"), err));
            }
            if (!(v instanceof String)) {
                throw new RequestError(err);
            }
            switch ((String) v) {
            case "DEFAULT":
                return Converter.DEFAULT;
            case "NUMBER":
                return Converter.NUMBER;
            case "FILE":
                return Converter.FILE;
            case "PATH":
                return Converter.PATH;
            case "URL":
                return Converter.URL;
            case "DATE":
                return Converter.DATE;
            case "CLASS":
                return Converter.CLASS;
            case "OBJECT":
                return Converter.OBJECT;
            default:
                throw new RequestError(err);
            }
        }

        DeprecatedAttributes deprecated(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if (!(v instanceof Map)) {
                throw new RequestError(err);
            }
            final Map<?, ?> m = (Map<?, ?>) v;
            final Object d = m.get("description");
            final Object f = m.get("forRemoval");
            final Object s = m.get("since");
            if (d != null && !(d instanceof String) || m.containsKey("forRemoval") && !(f instanceof Boolean)
                    || s != null && !(s instanceof String)) {
                throw new RequestError(err);
            }
            final DeprecatedAttributes.Builder b = DeprecatedAttributes.builder();
            if (m.containsKey("description")) {
                b.setDescription((String) d);
            }
            if (m.containsKey("forRemoval")) {
                b.setForRemoval((Boolean) f);
            }
            if (m.containsKey("since")) {
                b.setSince((String) s);
            }
            return b.get();
        }

        Consumer<Option> handler(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if ("default".equals(v)) {
                return CommandLine.Builder.DEPRECATED_HANDLER;
            }
            if ("collect".equals(v)) {
                if (handled == null) {
                    handled = new ArrayList<>();
                }
                final List<String> sink = handled;
                return o -> sink.add(o.getKey());
            }
            throw new RequestError(err);
        }

        Comparator<Option> comparator(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if ("DEFAULT".equals(v)) {
                return AbstractHelpFormatter.DEFAULT_COMPARATOR;
            }
            if ("REVERSED".equals(v)) {
                return AbstractHelpFormatter.DEFAULT_COMPARATOR.reversed();
            }
            if ("NONE".equals(v)) {
                return (a, b) -> 0;
            }
            throw new RequestError(err);
        }

        Function<Option, String> deprecatedFormat(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if ("SIMPLE_DEPRECATED_FORMAT".equals(v)) {
                return OptionFormatter.SIMPLE_DEPRECATED_FORMAT;
            }
            if ("COMPLEX_DEPRECATED_FORMAT".equals(v)) {
                return OptionFormatter.COMPLEX_DEPRECATED_FORMAT;
            }
            if ("NO_DEPRECATED_FORMAT".equals(v)) {
                return OptionFormatter.NO_DEPRECATED_FORMAT;
            }
            if ("DESCRIPTION_AND_ATTRIBUTES".equals(v)) {
                return o -> String.format("%s [%s]", HelpFormatter.getDescription(o), o.getDeprecated());
            }
            throw new RequestError(err);
        }

        BiFunction<OptionFormatter, Boolean, String> syntaxFormat(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if ("BOTH_OPT".equals(v)) {
                return (f, required) -> (required ? "" : "?") + f.getBothOpt() + f.getArgName();
            }
            throw new RequestError(err);
        }

        Object object(final Object v, final String err) {
            if (v == null || v instanceof String || v instanceof Boolean) {
                return v;
            }
            if (v instanceof Double) {
                final double d = (Double) v;
                if (d == Math.rint(d) && d >= Integer.MIN_VALUE && d <= Integer.MAX_VALUE) {
                    return Integer.valueOf((int) d);
                }
                if (d == Math.rint(d) && d >= -0x1p63 && d < 0x1p63) {
                    return Long.valueOf((long) d);
                }
                return v;
            }
            if (!(v instanceof Map)) {
                throw new RequestError(err);
            }
            final Map<?, ?> m = (Map<?, ?>) v;
            final Object t = m.get("$type");
            final Object s = m.get("value");
            if (!(t instanceof String) || !(s instanceof String)) {
                throw new RequestError(err);
            }
            final String value = (String) s;
            try {
                switch ((String) t) {
                case "java.lang.String":
                    return value;
                case "java.lang.Boolean":
                    return Boolean.valueOf(value);
                case "java.lang.Character":
                    if (value.length() != 1) {
                        throw new RequestError("bad value");
                    }
                    return Character.valueOf(value.charAt(0));
                case "java.lang.Byte":
                    return Byte.valueOf(value);
                case "java.lang.Short":
                    return Short.valueOf(value);
                case "java.lang.Integer":
                    return Integer.valueOf(value);
                case "java.lang.Long":
                    return Long.valueOf(value);
                case "java.lang.Float":
                    return Float.valueOf(value);
                case "java.lang.Double":
                    return Double.valueOf(value);
                case "java.math.BigInteger":
                    return new BigInteger(value);
                case "java.math.BigDecimal":
                    return new BigDecimal(value);
                default:
                    throw new RequestError(err);
                }
            } catch (final NumberFormatException e) {
                throw new RequestError("bad value");
            }
        }

        Object[] objects(final Object v, final String err) {
            if (v == null) {
                return null;
            }
            if (!(v instanceof List)) {
                throw new RequestError(err);
            }
            final List<?> l = (List<?>) v;
            final Object[] out = new Object[l.size()];
            for (int i = 0; i < out.length; i++) {
                out[i] = object(l.get(i), err);
            }
            return out;
        }

        /** A Supplier argument: null or {"supplies": V}. */
        <T> Supplier<T> supplier(final Object v, final String err, final Function<Object, T> convert) {
            if (v == null) {
                return null;
            }
            if (!(v instanceof Map) || !((Map<?, ?>) v).containsKey("supplies")) {
                throw new RequestError(err);
            }
            final T value = convert.apply(((Map<?, ?>) v).get("supplies"));
            return () -> value;
        }

        int intValue(final Object v, final String err) {
            if (!(v instanceof Double)) {
                throw new RequestError(err);
            }
            final double d = (Double) v;
            if (d != Math.rint(d) || d < Integer.MIN_VALUE || d > Integer.MAX_VALUE) {
                throw new RequestError(err);
            }
            return (int) d;
        }

        TextStyle.Builder styleBuilder(final Object v, final String err) {
            if (!(v instanceof Map)) {
                throw new RequestError(err);
            }
            final Map<?, ?> m = (Map<?, ?>) v;
            final TextStyle.Builder b = TextStyle.builder();
            if (m.containsKey("textStyle")) {
                b.setTextStyle(styleBuilder(m.get("textStyle"), err).get());
            }
            if (m.containsKey("alignment")) {
                final Object a = m.get("alignment");
                if (a == null) {
                    b.setAlignment(null);
                } else if ("LEFT".equals(a)) {
                    b.setAlignment(TextStyle.Alignment.LEFT);
                } else if ("CENTER".equals(a)) {
                    b.setAlignment(TextStyle.Alignment.CENTER);
                } else if ("RIGHT".equals(a)) {
                    b.setAlignment(TextStyle.Alignment.RIGHT);
                } else {
                    throw new RequestError(err);
                }
            }
            if (m.containsKey("leftPad")) {
                b.setLeftPad(intValue(m.get("leftPad"), err));
            }
            if (m.containsKey("indent")) {
                b.setIndent(intValue(m.get("indent"), err));
            }
            if (m.containsKey("scalable")) {
                if (!(m.get("scalable") instanceof Boolean)) {
                    throw new RequestError(err);
                }
                b.setScalable((Boolean) m.get("scalable"));
            }
            if (m.containsKey("minWidth")) {
                b.setMinWidth(intValue(m.get("minWidth"), err));
            }
            if (m.containsKey("maxWidth")) {
                b.setMaxWidth(intValue(m.get("maxWidth"), err));
            }
            return b;
        }

        List<TextStyle> styles(final Object v, final String err) {
            if (!(v instanceof List)) {
                throw new RequestError(err);
            }
            final List<TextStyle> out = new ArrayList<>();
            for (final Object o : (List<?>) v) {
                out.add(styleBuilder(o, err).get());
            }
            return out;
        }

        List<String> stringItems(final Object v, final String err) {
            if (!(v instanceof List)) {
                throw new RequestError(err);
            }
            final List<String> out = new ArrayList<>();
            for (final Object o : (List<?>) v) {
                if (o != null && !(o instanceof String)) {
                    throw new RequestError(err);
                }
                out.add((String) o);
            }
            return out;
        }

        TableDefinition table(final Object v, final String err) {
            if (!(v instanceof Map)) {
                throw new RequestError(err);
            }
            final Map<?, ?> m = (Map<?, ?>) v;
            final Object caption = m.get("caption");
            if (caption != null && !(caption instanceof String)) {
                throw new RequestError(err);
            }
            final List<TextStyle> styles = styles(m.get("styles"), err);
            final List<String> headers = stringItems(m.get("headers"), err);
            if (!(m.get("rows") instanceof List)) {
                throw new RequestError(err);
            }
            final List<List<String>> rows = new ArrayList<>();
            for (final Object r : (List<?>) m.get("rows")) {
                rows.add(stringItems(r, err));
            }
            return TableDefinition.from((String) caption, styles, headers, rows);
        }

        ProbeAppendable appendable(final Object v, final StringBuilder out, final String err) {
            if (!(v instanceof Map)) {
                throw new RequestError(err);
            }
            final Map<?, ?> m = (Map<?, ?>) v;
            final Integer maxWidth = m.containsKey("maxWidth") ? intValue(m.get("maxWidth"), err) : null;
            final Integer leftPad = m.containsKey("leftPad") ? intValue(m.get("leftPad"), err) : null;
            final Integer indent = m.containsKey("indent") ? intValue(m.get("indent"), err) : null;
            final ProbeAppendable a = new ProbeAppendable(out);
            if (maxWidth != null) {
                a.setMaxWidth(maxWidth);
            }
            if (leftPad != null) {
                a.setLeftPad(leftPad);
            }
            if (indent != null) {
                a.setIndent(indent);
            }
            return a;
        }

        // ---------------------------------------------------- specs

        void register(final Map<String, Object> m, final Object built) {
            if (m.containsKey("id")) {
                final String id = str(m.get("id"), "id");
                if (id == null) {
                    throw new RequestError("bad member: id");
                }
                refs.put(id, built);
            }
        }

        Object ref(final Map<String, Object> m, final Class<?> kind) {
            final Object id = m.get("ref");
            final Object r = id instanceof String ? refs.get(id) : null;
            if (!kind.isInstance(r)) {
                throw new RequestError("bad ref: " + (id instanceof String ? (String) id : toJson(id)));
            }
            return r;
        }

        Option option(final Object v) {
            if (v == null) {
                return null;
            }
            final Map<String, Object> m = map(v, "option");
            if (m.containsKey("ref")) {
                return (Option) ref(m, Option.class);
            }
            final Option option;
            if (m.containsKey("new")) {
                final List<Object> a = list(m.get("new"), "new");
                if (a.size() == 2) {
                    option = new Option(str(a.get(0), "new"), str(a.get(1), "new"));
                } else if (a.size() == 3) {
                    option = new Option(str(a.get(0), "new"), bool(a.get(1), "new"), str(a.get(2), "new"));
                } else if (a.size() == 4) {
                    option = new Option(str(a.get(0), "new"), str(a.get(1), "new"), bool(a.get(2), "new"), str(a.get(3), "new"));
                } else {
                    throw new RequestError("bad member: new");
                }
            } else if (m.containsKey("builder")) {
                final List<Call> calls = calls(m.get("builder"), "builder");
                final Option.Builder b = m.containsKey("of") ? Option.builder(str(m.get("of"), "of")) : Option.builder();
                for (final Call c : calls) {
                    builderCall(b, c);
                }
                final Object terminal = m.containsKey("terminal") ? m.get("terminal") : "get";
                if ("get".equals(terminal)) {
                    option = b.get();
                } else if ("build".equals(terminal)) {
                    option = b.build();
                } else {
                    throw new RequestError("bad member: terminal");
                }
            } else if (m.containsKey("optionBuilder")) {
                option = optionBuilder(m);
            } else {
                throw new RequestError("bad member: option");
            }
            if (m.containsKey("then")) {
                for (final Call c : calls(m.get("then"), "then")) {
                    if (!setter(option, c)) {
                        throw c.unknown();
                    }
                }
            }
            register(m, option);
            return option;
        }

        void builderCall(final Option.Builder b, final Call c) {
            switch (c.sig) {
            case "argName(String)":
                c.arity(1);
                b.argName(c.s(0));
                break;
            case "converter(Converter)":
                c.arity(1);
                b.converter(converter(c.arg(0), "bad arguments: " + c.sig));
                break;
            case "deprecated()":
                c.arity(0);
                b.deprecated();
                break;
            case "deprecated(DeprecatedAttributes)":
                c.arity(1);
                b.deprecated(deprecated(c.arg(0), "bad arguments: " + c.sig));
                break;
            case "desc(String)":
                c.arity(1);
                b.desc(c.s(0));
                break;
            case "hasArg()":
                c.arity(0);
                b.hasArg();
                break;
            case "hasArg(boolean)":
                c.arity(1);
                b.hasArg(c.b(0));
                break;
            case "hasArgs()":
                c.arity(0);
                b.hasArgs();
                break;
            case "longOpt(String)":
                c.arity(1);
                b.longOpt(c.s(0));
                break;
            case "numberOfArgs(int)":
                c.arity(1);
                b.numberOfArgs(c.i(0));
                break;
            case "option(String)":
                c.arity(1);
                b.option(c.s(0));
                break;
            case "optionalArg(boolean)":
                c.arity(1);
                b.optionalArg(c.b(0));
                break;
            case "required()":
                c.arity(0);
                b.required();
                break;
            case "required(boolean)":
                c.arity(1);
                b.required(c.b(0));
                break;
            case "since(String)":
                c.arity(1);
                b.since(c.s(0));
                break;
            case "type(Class)":
                c.arity(1);
                b.type(type(c.arg(0), "bad arguments: " + c.sig));
                break;
            case "valueSeparator()":
                c.arity(0);
                b.valueSeparator();
                break;
            case "valueSeparator(char)":
                c.arity(1);
                b.valueSeparator(c.c(0));
                break;
            default:
                throw c.unknown();
            }
        }

        @SuppressWarnings("deprecation")
        Option optionBuilder(final Map<String, Object> m) {
            final List<Call> calls = calls(m.get("optionBuilder"), "optionBuilder");
            final List<Runnable> steps = new ArrayList<>();
            for (final Call c : calls) {
                switch (c.sig) {
                case "hasArg()":
                    c.arity(0);
                    steps.add(OptionBuilder::hasArg);
                    break;
                case "hasArg(boolean)": {
                    c.arity(1);
                    final boolean v = c.b(0);
                    steps.add(() -> OptionBuilder.hasArg(v));
                    break;
                }
                case "hasArgs()":
                    c.arity(0);
                    steps.add(OptionBuilder::hasArgs);
                    break;
                case "hasArgs(int)": {
                    c.arity(1);
                    final int v = c.i(0);
                    steps.add(() -> OptionBuilder.hasArgs(v));
                    break;
                }
                case "hasOptionalArg()":
                    c.arity(0);
                    steps.add(OptionBuilder::hasOptionalArg);
                    break;
                case "hasOptionalArgs()":
                    c.arity(0);
                    steps.add(OptionBuilder::hasOptionalArgs);
                    break;
                case "hasOptionalArgs(int)": {
                    c.arity(1);
                    final int v = c.i(0);
                    steps.add(() -> OptionBuilder.hasOptionalArgs(v));
                    break;
                }
                case "isRequired()":
                    c.arity(0);
                    steps.add(OptionBuilder::isRequired);
                    break;
                case "isRequired(boolean)": {
                    c.arity(1);
                    final boolean v = c.b(0);
                    steps.add(() -> OptionBuilder.isRequired(v));
                    break;
                }
                case "withArgName(String)": {
                    c.arity(1);
                    final String v = c.s(0);
                    steps.add(() -> OptionBuilder.withArgName(v));
                    break;
                }
                case "withDescription(String)": {
                    c.arity(1);
                    final String v = c.s(0);
                    steps.add(() -> OptionBuilder.withDescription(v));
                    break;
                }
                case "withLongOpt(String)": {
                    c.arity(1);
                    final String v = c.s(0);
                    steps.add(() -> OptionBuilder.withLongOpt(v));
                    break;
                }
                case "withType(Class)": {
                    c.arity(1);
                    final Class<?> v = type(c.arg(0), "bad arguments: " + c.sig);
                    steps.add(() -> OptionBuilder.withType(v));
                    break;
                }
                case "withValueSeparator()":
                    c.arity(0);
                    steps.add(OptionBuilder::withValueSeparator);
                    break;
                case "withValueSeparator(char)": {
                    c.arity(1);
                    final char v = c.c(0);
                    steps.add(() -> OptionBuilder.withValueSeparator(v));
                    break;
                }
                default:
                    throw c.unknown();
                }
            }
            final Object create = m.get("create");
            if (m.containsKey("create") && create != null && !(create instanceof String)) {
                final Map<String, Object> cm = map(create, "create");
                final Object ch = cm.get("char");
                if (!(ch instanceof String) || ((String) ch).length() != 1) {
                    throw new RequestError("bad member: create");
                }
            }
            steps.forEach(Runnable::run);
            if (!m.containsKey("create")) {
                return OptionBuilder.create();
            }
            if (create == null || create instanceof String) {
                return OptionBuilder.create((String) create);
            }
            return OptionBuilder.create(((String) ((Map<?, ?>) create).get("char")).charAt(0));
        }

        boolean setter(final Option o, final Call c) {
            switch (c.sig) {
            case "setArgName(String)":
                c.arity(1);
                o.setArgName(c.s(0));
                return true;
            case "setArgs(int)":
                c.arity(1);
                o.setArgs(c.i(0));
                return true;
            case "setConverter(Converter)":
                c.arity(1);
                o.setConverter(converter(c.arg(0), "bad arguments: " + c.sig));
                return true;
            case "setDescription(String)":
                c.arity(1);
                o.setDescription(c.s(0));
                return true;
            case "setLongOpt(String)":
                c.arity(1);
                o.setLongOpt(c.s(0));
                return true;
            case "setOptionalArg(boolean)":
                c.arity(1);
                o.setOptionalArg(c.b(0));
                return true;
            case "setRequired(boolean)":
                c.arity(1);
                o.setRequired(c.b(0));
                return true;
            case "setType(Class)":
                c.arity(1);
                o.setType(type(c.arg(0), "bad arguments: " + c.sig));
                return true;
            case "setValueSeparator(char)":
                c.arity(1);
                o.setValueSeparator(c.c(0));
                return true;
            default:
                return false;
            }
        }

        OptionGroup group(final Object v) {
            if (v == null) {
                return null;
            }
            final Map<String, Object> m = map(v, "group");
            if (m.containsKey("ref")) {
                return (OptionGroup) ref(m, OptionGroup.class);
            }
            final OptionGroup g = new OptionGroup();
            if (m.containsKey("calls")) {
                for (final Call c : calls(m.get("calls"), "calls")) {
                    groupMutator(g, c);
                }
            }
            register(m, g);
            return g;
        }

        boolean groupMutator(final OptionGroup g, final Call c) {
            switch (c.sig) {
            case "addOption(Option)":
                c.arity(1);
                g.addOption(option(c.arg(0)));
                return true;
            case "setRequired(boolean)":
                c.arity(1);
                g.setRequired(c.b(0));
                return true;
            case "setSelected(Option)": {
                c.arity(1);
                final Option o = option(c.arg(0));
                try {
                    g.setSelected(o);
                } catch (final AlreadySelectedException e) {
                    throw new Wrapped(e);
                }
                return true;
            }
            default:
                throw c.unknown();
            }
        }

        Options options(final Object v) {
            if (v instanceof Map) {
                final Map<String, Object> m = map(v, "options");
                if (!m.containsKey("pattern")) {
                    throw new RequestError("bad member: options");
                }
                final String pattern = str(m.get("pattern"), "pattern");
                return PatternOptionBuilder.parsePattern(pattern);
            }
            final Options options = new Options();
            for (final Call c : calls(v, "options")) {
                if (!optionsMutator(options, c)) {
                    throw c.unknown();
                }
            }
            return options;
        }

        boolean optionsMutator(final Options options, final Call c) {
            switch (c.sig) {
            case "addOption(Option)":
                c.arity(1);
                options.addOption(option(c.arg(0)));
                return true;
            case "addOption(String,String)":
                c.arity(2);
                options.addOption(c.s(0), c.s(1));
                return true;
            case "addOption(String,boolean,String)":
                c.arity(3);
                options.addOption(c.s(0), c.b(1), c.s(2));
                return true;
            case "addOption(String,String,boolean,String)":
                c.arity(4);
                options.addOption(c.s(0), c.s(1), c.b(2), c.s(3));
                return true;
            case "addOptionGroup(OptionGroup)":
                c.arity(1);
                options.addOptionGroup(group(c.arg(0)));
                return true;
            case "addOptions(Options)":
                c.arity(1);
                options.addOptions(options(c.arg(0)));
                return true;
            case "addRequiredOption(String,String,boolean,String)":
                c.arity(4);
                options.addRequiredOption(c.s(0), c.s(1), c.b(2), c.s(3));
                return true;
            default:
                return false;
            }
        }

        List<Option> optionList(final Object v, final Call c) {
            if (!(v instanceof List)) {
                throw c.badArgs();
            }
            final List<Option> out = new ArrayList<>();
            for (final Object o : (List<?>) v) {
                out.add(option(o));
            }
            return out;
        }

        // ---------------------------------------------------- views

        Map<String, Object> optView(final Option o) {
            if (o == null) {
                return null;
            }
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("opt", o.getOpt());
            m.put("longOpt", o.getLongOpt());
            m.put("argName", o.getArgName());
            m.put("description", o.getDescription());
            m.put("args", o.getArgs());
            m.put("optionalArg", o.hasOptionalArg());
            m.put("required", o.isRequired());
            m.put("type", String.valueOf(o.getType()));
            m.put("valueSeparator", String.valueOf(o.getValueSeparator()));
            m.put("since", o.getSince());
            m.put("deprecated", depView(o.getDeprecated()));
            m.put("values", new ArrayList<>(o.getValuesList()));
            m.put("string", o.toString());
            return m;
        }

        List<Object> optViews(final Iterable<Option> options) {
            final List<Object> out = new ArrayList<>();
            for (final Option o : options) {
                out.add(optView(o));
            }
            return out;
        }

        Map<String, Object> compact(final Option o) {
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("opt", o.getOpt());
            m.put("longOpt", o.getLongOpt());
            m.put("values", new ArrayList<>(o.getValuesList()));
            return m;
        }

        Map<String, Object> depView(final DeprecatedAttributes d) {
            if (d == null) {
                return null;
            }
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("description", d.getDescription());
            m.put("since", d.getSince());
            m.put("forRemoval", d.isForRemoval());
            m.put("string", d.toString());
            return m;
        }

        Map<String, Object> groupView(final OptionGroup g) {
            if (g == null) {
                return null;
            }
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("names", new ArrayList<>(g.getNames()));
            m.put("required", g.isRequired());
            m.put("selected", g.getSelected());
            m.put("string", g.toString());
            return m;
        }

        List<Object> requiredView(final List<?> required) {
            if (required == null) {
                return null;
            }
            final List<Object> out = new ArrayList<>();
            for (final Object o : required) {
                out.add(o instanceof OptionGroup ? groupView((OptionGroup) o) : o);
            }
            return out;
        }

        Object obj(final Object o) {
            if (o == null) {
                return null;
            }
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("class", o.getClass().getName());
            if (o.getClass().isArray()) {
                final List<Object> items = new ArrayList<>();
                for (int i = 0; i < Array.getLength(o); i++) {
                    items.add(obj(Array.get(o, i)));
                }
                m.put("items", items);
            } else {
                m.put("string", String.valueOf(o));
            }
            return m;
        }

        List<Object> stringList(final String[] a) {
            if (a == null) {
                return null;
            }
            final List<Object> out = new ArrayList<>();
            for (final String s : a) {
                out.add(s);
            }
            return out;
        }

        Map<String, Object> optionsView(final Options options) {
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("options", optViews(options.getOptions()));
            m.put("required", requiredView(options.getRequiredOptions()));
            m.put("string", options.toString());
            return m;
        }

        Map<String, Object> formatterView(final OptionFormatter f) {
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("opt", f.getOpt());
            m.put("longOpt", f.getLongOpt());
            m.put("bothOpt", f.getBothOpt());
            m.put("argName", f.getArgName());
            m.put("description", f.getDescription());
            m.put("since", f.getSince());
            m.put("required", f.isRequired());
            m.put("syntax", f.toSyntaxOption());
            return m;
        }

        Map<String, Object> tableView(final TableDefinition t) {
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("caption", t.caption());
            final List<Object> styles = new ArrayList<>();
            for (final TextStyle s : t.columnTextStyles()) {
                styles.add(s.toString());
            }
            m.put("styles", styles);
            m.put("headers", new ArrayList<>(t.headers()));
            final List<Object> rows = new ArrayList<>();
            for (final List<String> r : t.rows()) {
                rows.add(new ArrayList<>(r));
            }
            m.put("rows", rows);
            return m;
        }

        Map<String, Object> errView(final Throwable e) {
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("name", e instanceof RequestError ? "RequestError" : e.getClass().getName());
            m.put("message", e.getMessage());
            if (e instanceof AmbiguousOptionException) {
                m.put("option", ((AmbiguousOptionException) e).getOption());
                m.put("matchingOptions", new ArrayList<>(((AmbiguousOptionException) e).getMatchingOptions()));
            } else if (e instanceof UnrecognizedOptionException) {
                m.put("option", ((UnrecognizedOptionException) e).getOption());
            } else if (e instanceof MissingArgumentException) {
                final Option o = ((MissingArgumentException) e).getOption();
                m.put("option", o == null ? null : o.getKey());
            } else if (e instanceof AlreadySelectedException) {
                final Option o = ((AlreadySelectedException) e).getOption();
                m.put("option", o == null ? null : o.getKey());
                m.put("group", groupView(((AlreadySelectedException) e).getOptionGroup()));
            } else if (e instanceof MissingOptionException) {
                m.put("missingOptions", requiredView(((MissingOptionException) e).getMissingOptions()));
            }
            return m;
        }

        Map<String, Object> error(final Throwable e) {
            failed = true;
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("error", errView(e));
            return m;
        }

        // ---------------------------------------------------- operations

        interface Body {
            Object run() throws Exception;
        }

        /** Runs one call; a library exception becomes its {"error": ERR} result. */
        Object guarded(final Body body) {
            try {
                return body.run();
            } catch (final RequestError e) {
                throw e;
            } catch (final Wrapped w) {
                return error(w.getCause());
            } catch (final Throwable e) {
                return error(e);
            }
        }

        Object handle(final Map<String, Object> req) throws Exception {
            final Object op = req.get("op");
            if (!(op instanceof String)) {
                throw new RequestError("unknown op: " + (req.containsKey("op") ? toJson(op) : "undefined"));
            }
            switch ((String) op) {
            case "parse":
                return parseOp(req);
            case "commandLine":
                return commandLineOp(req);
            case "option":
                return optionOp(req);
            case "options":
                return optionsOp(req);
            case "group":
                return groupOp(req);
            case "pattern":
                return patternOp(req);
            case "convert":
                return convertOp(req);
            case "helpFormatter":
                return helpFormatterOp(req);
            case "help":
                return helpOp(req);
            case "optionFormatter":
                return optionFormatterOp(req);
            case "textHelp":
                return textHelpOp(req);
            case "textStyle":
                return textStyleOp(req);
            default:
                throw new RequestError("unknown op: " + toJson(op));
            }
        }

        List<Call> member(final Map<String, Object> req, final String name) {
            return req.containsKey(name) ? calls(req.get(name), name) : new ArrayList<>();
        }

        Map<String, Object> results(final List<Object> results) {
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("results", results);
            return m;
        }

        // ---- parse

        @SuppressWarnings("deprecation")
        Object parseOp(final Map<String, Object> req) throws Exception {
            final Object kind = req.containsKey("parser") ? req.get("parser") : "DefaultParser";
            final CommandLineParser parser;
            if ("DefaultParser".equals(kind)) {
                if (req.containsKey("builder")) {
                    final Map<String, Object> b = map(req.get("builder"), "builder");
                    final DefaultParser.Builder builder = DefaultParser.builder();
                    if (b.containsKey("allowPartialMatching")) {
                        builder.setAllowPartialMatching(bool(b.get("allowPartialMatching"), "allowPartialMatching"));
                    }
                    if (b.containsKey("stripLeadingAndTrailingQuotes")) {
                        final Object s = b.get("stripLeadingAndTrailingQuotes");
                        if (s != null && !(s instanceof Boolean)) {
                            throw new RequestError("bad member: stripLeadingAndTrailingQuotes");
                        }
                        builder.setStripLeadingAndTrailingQuotes((Boolean) s);
                    }
                    if (b.containsKey("deprecatedHandler")) {
                        builder.setDeprecatedHandler(handler(b.get("deprecatedHandler"), "bad member: deprecatedHandler"));
                    }
                    parser = builder.get();
                } else if (req.containsKey("allowPartialMatching")) {
                    parser = new DefaultParser(bool(req.get("allowPartialMatching"), "allowPartialMatching"));
                } else {
                    parser = new DefaultParser();
                }
            } else if ("PosixParser".equals(kind)) {
                parser = new PosixParser();
            } else if ("GnuParser".equals(kind)) {
                parser = new GnuParser();
            } else if ("BasicParser".equals(kind)) {
                parser = new BasicParser();
            } else {
                throw new RequestError("bad member: parser");
            }
            final Options options = options(req.containsKey("options") ? req.get("options") : new ArrayList<>());
            final List<Object> out = new ArrayList<>();
            for (final Object p : list(req.containsKey("parses") ? req.get("parses") : new ArrayList<>(), "parses")) {
                out.add(parseCall(parser, options, map(p, "parses")));
            }
            return results(out);
        }

        Object parseCall(final CommandLineParser parser, final Options options, final Map<String, Object> p) throws Exception {
            final String[] args;
            if (p.containsKey("args") && p.get("args") != null) {
                final List<Object> l = list(p.get("args"), "args");
                args = new String[l.size()];
                for (int i = 0; i < args.length; i++) {
                    args[i] = str(l.get(i), "args");
                }
            } else {
                args = null;
            }
            final boolean hasProps = p.containsKey("properties");
            Properties props = null;
            if (hasProps && p.get("properties") != null) {
                props = new Properties();
                for (final Object e : list(p.get("properties"), "properties")) {
                    final List<Object> kv = list(e, "properties");
                    if (kv.size() != 2 || !(kv.get(0) instanceof String) || !(kv.get(1) instanceof String)) {
                        throw new RequestError("bad member: properties");
                    }
                    props.setProperty((String) kv.get(0), (String) kv.get(1));
                }
            }
            final boolean hasStop = p.containsKey("stopAtNonOption");
            final boolean stop = hasStop && bool(p.get("stopAtNonOption"), "stopAtNonOption");
            DefaultParser.NonOptionAction action = null;
            final boolean hasAction = p.containsKey("nonOptionAction");
            if (hasAction) {
                if (!(parser instanceof DefaultParser)) {
                    throw new RequestError("bad member: nonOptionAction");
                }
                final Object a = p.get("nonOptionAction");
                if (a != null) {
                    if (!(a instanceof String)) {
                        throw new RequestError("bad member: nonOptionAction");
                    }
                    try {
                        action = DefaultParser.NonOptionAction.valueOf((String) a);
                    } catch (final IllegalArgumentException e) {
                        throw new RequestError("bad member: nonOptionAction");
                    }
                }
            }
            final List<Call> queries = member(p, "queries");
            final int mark = handled == null ? 0 : handled.size();
            final Properties fprops = props;
            final DefaultParser.NonOptionAction faction = action;
            final Object parsed = guarded(() -> {
                if (hasAction) {
                    return ((DefaultParser) parser).parse(options, fprops, faction, args);
                }
                if (hasProps && hasStop) {
                    return parser instanceof DefaultParser ? ((DefaultParser) parser).parse(options, args, fprops, stop)
                        : ((Parser) parser).parse(options, args, fprops, stop);
                }
                if (hasProps) {
                    return parser instanceof DefaultParser ? ((DefaultParser) parser).parse(options, args, fprops)
                        : ((Parser) parser).parse(options, args, fprops);
                }
                if (hasStop) {
                    return parser.parse(options, args, stop);
                }
                return parser.parse(options, args);
            });
            if (!(parsed instanceof CommandLine)) {
                return parsed;
            }
            return commandLineResult((CommandLine) parsed, queries, mark);
        }

        Map<String, Object> commandLineResult(final CommandLine cl, final List<Call> queries, final int mark) {
            final List<Object> results = new ArrayList<>();
            for (final Call q : queries) {
                results.add(query(cl, q));
            }
            final Map<String, Object> m = new LinkedHashMap<>();
            m.put("args", new ArrayList<>(cl.getArgList()));
            final List<Object> opts = new ArrayList<>();
            for (final Option o : cl.getOptions()) {
                opts.add(compact(o));
            }
            m.put("options", opts);
            m.put("queries", results);
            if (handled != null) {
                m.put("handled", new ArrayList<>(handled.subList(mark, handled.size())));
            }
            return m;
        }

        /** The first parameter of a CommandLine query: its declared type and value. */
        static final class Sel {
            final String type;
            final Object value;

            Sel(final String type, final Object value) {
                this.type = type;
                this.value = value;
            }

            char ch() {
                return (Character) value;
            }

            String str() {
                return (String) value;
            }

            Option option() {
                return (Option) value;
            }

            OptionGroup group() {
                return (OptionGroup) value;
            }
        }

        /** The CommandLine query overloads: name -> the second parameter types it takes ("" for none). */
        static final Map<String, List<String>> QUERY_OVERLOADS = new LinkedHashMap<>();
        static {
            QUERY_OVERLOADS.put("hasOption", List.of(""));
            QUERY_OVERLOADS.put("getOptionValue", List.of("", "String", "Supplier"));
            QUERY_OVERLOADS.put("getOptionValues", List.of(""));
            QUERY_OVERLOADS.put("getOptionCount", List.of(""));
            QUERY_OVERLOADS.put("getOptionObject", List.of(""));
            QUERY_OVERLOADS.put("getOptionProperties", List.of(""));
            QUERY_OVERLOADS.put("getParsedOptionValue", List.of("", "Object", "Supplier"));
            QUERY_OVERLOADS.put("getParsedOptionValues", List.of("", "Object[]", "Supplier"));
        }

        static boolean selectorAllowed(final String name, final String type) {
            switch (name) {
            case "getOptionCount":
                return !type.equals("OptionGroup");
            case "getOptionObject":
                return type.equals("char") || type.equals("String");
            case "getOptionProperties":
                return type.equals("String") || type.equals("Option");
            default:
                return true;
            }
        }

        Object query(final CommandLine cl, final Call c) {
            switch (c.sig) {
            case "getArgList()":
                c.arity(0);
                return guarded(() -> new ArrayList<>(cl.getArgList()));
            case "getArgs()":
                c.arity(0);
                return guarded(() -> stringList(cl.getArgs()));
            case "getOptions()":
                c.arity(0);
                return guarded(() -> {
                    final List<Object> out = new ArrayList<>();
                    for (final Option o : cl.getOptions()) {
                        out.add(compact(o));
                    }
                    return out;
                });
            case "iterator()":
                c.arity(0);
                return guarded(() -> {
                    final List<Object> out = new ArrayList<>();
                    for (final Iterator<Option> it = cl.iterator(); it.hasNext();) {
                        out.add(compact(it.next()));
                    }
                    return out;
                });
            default:
                break;
            }
            final int open = c.sig.indexOf('(');
            if (open < 0 || !c.sig.endsWith(")")) {
                throw c.unknown();
            }
            final String name = c.sig.substring(0, open);
            final String[] types = c.sig.substring(open + 1, c.sig.length() - 1).split(",", -1);
            final List<String> seconds = QUERY_OVERLOADS.get(name);
            if (seconds == null || types.length > 2) {
                throw c.unknown();
            }
            final String t0 = types[0];
            final String t1 = types.length == 2 ? types[1] : "";
            if (!(t0.equals("char") || t0.equals("String") || t0.equals("Option") || t0.equals("OptionGroup"))
                    || !selectorAllowed(name, t0) || t1.isEmpty() && types.length == 2 || !seconds.contains(t1)) {
                throw c.unknown();
            }
            c.arity(types.length);
            final String err = "bad arguments: " + c.sig;
            final Sel sel;
            switch (t0) {
            case "char":
                sel = new Sel(t0, c.c(0));
                break;
            case "String":
                sel = new Sel(t0, c.s(0));
                break;
            case "Option":
                sel = new Sel(t0, option(c.arg(0)));
                break;
            default:
                sel = new Sel(t0, group(c.arg(0)));
                break;
            }
            final Object second;
            switch (t1) {
            case "":
                second = null;
                break;
            case "String":
                second = c.s(1);
                break;
            case "Object":
                second = object(c.arg(1), err);
                break;
            case "Object[]":
                second = objects(c.arg(1), err);
                break;
            default:
                if (name.equals("getParsedOptionValues")) {
                    second = supplier(c.arg(1), err, v -> objects(v, err));
                } else if (name.equals("getParsedOptionValue")) {
                    second = supplier(c.arg(1), err, v -> object(v, err));
                } else {
                    second = supplier(c.arg(1), err, v -> {
                        if (v != null && !(v instanceof String)) {
                            throw new RequestError(err);
                        }
                        return (String) v;
                    });
                }
                break;
            }
            return guarded(() -> dispatchQuery(cl, name, sel, t1, second));
        }

        @SuppressWarnings({ "deprecation", "unchecked" })
        Object dispatchQuery(final CommandLine cl, final String name, final Sel sel, final String t1, final Object second)
                throws ParseException {
            final String t0 = sel.type;
            switch (name) {
            case "hasOption":
                switch (t0) {
                case "char":
                    return cl.hasOption(sel.ch());
                case "String":
                    return cl.hasOption(sel.str());
                case "Option":
                    return cl.hasOption(sel.option());
                default:
                    return cl.hasOption(sel.group());
                }
            case "getOptionValues":
                switch (t0) {
                case "char":
                    return stringList(cl.getOptionValues(sel.ch()));
                case "String":
                    return stringList(cl.getOptionValues(sel.str()));
                case "Option":
                    return stringList(cl.getOptionValues(sel.option()));
                default:
                    return stringList(cl.getOptionValues(sel.group()));
                }
            case "getOptionCount":
                switch (t0) {
                case "char":
                    return cl.getOptionCount(sel.ch());
                case "String":
                    return cl.getOptionCount(sel.str());
                default:
                    return cl.getOptionCount(sel.option());
                }
            case "getOptionObject":
                return t0.equals("char") ? obj(cl.getOptionObject(sel.ch())) : obj(cl.getOptionObject(sel.str()));
            case "getOptionProperties":
                return t0.equals("String") ? obj(cl.getOptionProperties(sel.str())) : obj(cl.getOptionProperties(sel.option()));
            case "getOptionValue":
                if (t1.isEmpty()) {
                    switch (t0) {
                    case "char":
                        return cl.getOptionValue(sel.ch());
                    case "String":
                        return cl.getOptionValue(sel.str());
                    case "Option":
                        return cl.getOptionValue(sel.option());
                    default:
                        return cl.getOptionValue(sel.group());
                    }
                }
                if (t1.equals("String")) {
                    final String d = (String) second;
                    switch (t0) {
                    case "char":
                        return cl.getOptionValue(sel.ch(), d);
                    case "String":
                        return cl.getOptionValue(sel.str(), d);
                    case "Option":
                        return cl.getOptionValue(sel.option(), d);
                    default:
                        return cl.getOptionValue(sel.group(), d);
                    }
                }
                final Supplier<String> ds = (Supplier<String>) second;
                switch (t0) {
                case "char":
                    return cl.getOptionValue(sel.ch(), ds);
                case "String":
                    return cl.getOptionValue(sel.str(), ds);
                case "Option":
                    return cl.getOptionValue(sel.option(), ds);
                default:
                    return cl.getOptionValue(sel.group(), ds);
                }
            case "getParsedOptionValue":
                if (t1.isEmpty()) {
                    switch (t0) {
                    case "char":
                        return obj(cl.getParsedOptionValue(sel.ch()));
                    case "String":
                        return obj(cl.getParsedOptionValue(sel.str()));
                    case "Option":
                        return obj(cl.getParsedOptionValue(sel.option()));
                    default:
                        return obj(cl.getParsedOptionValue(sel.group()));
                    }
                }
                if (t1.equals("Object")) {
                    final Object d = second;
                    switch (t0) {
                    case "char":
                        return obj(cl.getParsedOptionValue(sel.ch(), d));
                    case "String":
                        return obj(cl.getParsedOptionValue(sel.str(), d));
                    case "Option":
                        return obj(cl.getParsedOptionValue(sel.option(), d));
                    default:
                        return obj(cl.getParsedOptionValue(sel.group(), d));
                    }
                }
                final Supplier<Object> ps = (Supplier<Object>) second;
                switch (t0) {
                case "char":
                    return obj(cl.getParsedOptionValue(sel.ch(), ps));
                case "String":
                    return obj(cl.getParsedOptionValue(sel.str(), ps));
                case "Option":
                    return obj(cl.getParsedOptionValue(sel.option(), ps));
                default:
                    return obj(cl.getParsedOptionValue(sel.group(), ps));
                }
            case "getParsedOptionValues":
                if (t1.isEmpty()) {
                    switch (t0) {
                    case "char":
                        return obj(cl.getParsedOptionValues(sel.ch()));
                    case "String":
                        return obj(cl.getParsedOptionValues(sel.str()));
                    case "Option":
                        return obj(cl.getParsedOptionValues(sel.option()));
                    default:
                        return obj(cl.getParsedOptionValues(sel.group()));
                    }
                }
                if (t1.equals("Object[]")) {
                    final Object[] d = (Object[]) second;
                    switch (t0) {
                    case "char":
                        return obj(cl.getParsedOptionValues(sel.ch(), d));
                    case "String":
                        return obj(cl.getParsedOptionValues(sel.str(), d));
                    case "Option":
                        return obj(cl.getParsedOptionValues(sel.option(), d));
                    default:
                        return obj(cl.getParsedOptionValues(sel.group(), d));
                    }
                }
                final Supplier<Object[]> as = (Supplier<Object[]>) second;
                switch (t0) {
                case "char":
                    return obj(cl.getParsedOptionValues(sel.ch(), as));
                case "String":
                    return obj(cl.getParsedOptionValues(sel.str(), as));
                case "Option":
                    return obj(cl.getParsedOptionValues(sel.option(), as));
                default:
                    return obj(cl.getParsedOptionValues(sel.group(), as));
                }
            default:
                throw new IllegalStateException(name);
            }
        }

        // ---- commandLine

        @SuppressWarnings("deprecation")
        Object commandLineOp(final Map<String, Object> req) {
            final CommandLine.Builder b = CommandLine.builder();
            for (final Call c : member(req, "builder")) {
                switch (c.sig) {
                case "addArg(String)":
                    c.arity(1);
                    b.addArg(c.s(0));
                    break;
                case "addOption(Option)":
                    c.arity(1);
                    b.addOption(option(c.arg(0)));
                    break;
                case "setDeprecatedHandler(Consumer)":
                    c.arity(1);
                    b.setDeprecatedHandler(handler(c.arg(0), "bad arguments: " + c.sig));
                    break;
                default:
                    throw c.unknown();
                }
            }
            final Object terminal = req.containsKey("terminal") ? req.get("terminal") : "get";
            final CommandLine cl;
            if ("get".equals(terminal)) {
                cl = b.get();
            } else if ("build".equals(terminal)) {
                cl = b.build();
            } else {
                throw new RequestError("bad member: terminal");
            }
            return commandLineResult(cl, member(req, "queries"), 0);
        }

        // ---- option

        @SuppressWarnings("deprecation")
        Object optionOp(final Map<String, Object> req) {
            final Option o = option(req.get("option"));
            if (o == null) {
                throw new RequestError("bad member: option");
            }
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                out.add(optionCall(o, c));
            }
            return results(out);
        }

        @SuppressWarnings("deprecation")
        Object optionCall(final Option o, final Call c) {
            switch (c.sig) {
            case "addValue(String)": {
                c.arity(1);
                final String v = c.s(0);
                return guarded(() -> o.addValue(v));
            }
            case "clone()":
                c.arity(0);
                return guarded(() -> optView((Option) o.clone()));
            case "equals(Option)": {
                c.arity(1);
                final Option other = option(c.arg(0));
                return guarded(() -> o.equals(other));
            }
            case "equals(String)": {
                c.arity(1);
                final String other = c.s(0);
                return guarded(() -> o.equals(other));
            }
            case "getArgName()":
                c.arity(0);
                return guarded(o::getArgName);
            case "getArgs()":
                c.arity(0);
                return guarded(o::getArgs);
            case "getConverter(String)": {
                c.arity(1);
                final String v = c.s(0);
                return guarded(() -> obj(((Converter<?, ?>) o.getConverter()).apply(v)));
            }
            case "getDeprecated()":
                c.arity(0);
                return guarded(() -> depView(o.getDeprecated()));
            case "getDescription()":
                c.arity(0);
                return guarded(o::getDescription);
            case "getId()":
                c.arity(0);
                return guarded(o::getId);
            case "getKey()":
                c.arity(0);
                return guarded(o::getKey);
            case "getLongOpt()":
                c.arity(0);
                return guarded(o::getLongOpt);
            case "getOpt()":
                c.arity(0);
                return guarded(o::getOpt);
            case "getSince()":
                c.arity(0);
                return guarded(o::getSince);
            case "getType()":
                c.arity(0);
                return guarded(() -> obj(o.getType()));
            case "getValue()":
                c.arity(0);
                return guarded(() -> o.getValue());
            case "getValue(int)": {
                c.arity(1);
                final int i = c.i(0);
                return guarded(() -> o.getValue(i));
            }
            case "getValue(String)": {
                c.arity(1);
                final String d = c.s(0);
                return guarded(() -> o.getValue(d));
            }
            case "getValueSeparator()":
                c.arity(0);
                return guarded(() -> String.valueOf(o.getValueSeparator()));
            case "getValues()":
                c.arity(0);
                return guarded(() -> stringList(o.getValues()));
            case "getValuesList()":
                c.arity(0);
                return guarded(() -> new ArrayList<>(o.getValuesList()));
            case "hasArg()":
                c.arity(0);
                return guarded(o::hasArg);
            case "hasArgName()":
                c.arity(0);
                return guarded(o::hasArgName);
            case "hasArgs()":
                c.arity(0);
                return guarded(o::hasArgs);
            case "hasLongOpt()":
                c.arity(0);
                return guarded(o::hasLongOpt);
            case "hasOptionalArg()":
                c.arity(0);
                return guarded(o::hasOptionalArg);
            case "hasValueSeparator()":
                c.arity(0);
                return guarded(o::hasValueSeparator);
            case "hashCode()":
                c.arity(0);
                return guarded(o::hashCode);
            case "isDeprecated()":
                c.arity(0);
                return guarded(o::isDeprecated);
            case "isRequired()":
                c.arity(0);
                return guarded(o::isRequired);
            case "toString()":
                c.arity(0);
                return guarded(o::toString);
            default:
                if (setter(o, c)) {
                    return null;
                }
                throw c.unknown();
            }
        }

        // ---- options

        Object optionsOp(final Map<String, Object> req) {
            final Options options = options(req.containsKey("options") ? req.get("options") : new ArrayList<>());
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                out.add(optionsCall(options, c));
            }
            return results(out);
        }

        Object optionsCall(final Options options, final Call c) {
            switch (c.sig) {
            case "addOption(Option)": {
                c.arity(1);
                final Option o = option(c.arg(0));
                return guarded(() -> {
                    options.addOption(o);
                    return null;
                });
            }
            case "addOption(String,String)": {
                c.arity(2);
                final String a = c.s(0);
                final String b = c.s(1);
                return guarded(() -> {
                    options.addOption(a, b);
                    return null;
                });
            }
            case "addOption(String,boolean,String)": {
                c.arity(3);
                final String a = c.s(0);
                final boolean b = c.b(1);
                final String d = c.s(2);
                return guarded(() -> {
                    options.addOption(a, b, d);
                    return null;
                });
            }
            case "addOption(String,String,boolean,String)":
            case "addRequiredOption(String,String,boolean,String)": {
                c.arity(4);
                final String a = c.s(0);
                final String l = c.s(1);
                final boolean b = c.b(2);
                final String d = c.s(3);
                final boolean required = c.sig.startsWith("addRequired");
                return guarded(() -> {
                    if (required) {
                        options.addRequiredOption(a, l, b, d);
                    } else {
                        options.addOption(a, l, b, d);
                    }
                    return null;
                });
            }
            case "addOptionGroup(OptionGroup)": {
                c.arity(1);
                final OptionGroup g = group(c.arg(0));
                return guarded(() -> {
                    options.addOptionGroup(g);
                    return null;
                });
            }
            case "addOptions(Options)": {
                c.arity(1);
                final Options other = options(c.arg(0));
                return guarded(() -> {
                    options.addOptions(other);
                    return null;
                });
            }
            case "getMatchingOptions(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> new ArrayList<>(options.getMatchingOptions(s)));
            }
            case "getOption(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> optView(options.getOption(s)));
            }
            case "getOptionGroup(Option)": {
                c.arity(1);
                final Option o = option(c.arg(0));
                return guarded(() -> groupView(options.getOptionGroup(o)));
            }
            case "getOptions()":
                c.arity(0);
                return guarded(() -> optViews(options.getOptions()));
            case "getRequiredOptions()":
                c.arity(0);
                return guarded(() -> requiredView(options.getRequiredOptions()));
            case "hasLongOption(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> options.hasLongOption(s));
            }
            case "hasOption(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> options.hasOption(s));
            }
            case "hasShortOption(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> options.hasShortOption(s));
            }
            case "toString()":
                c.arity(0);
                return guarded(options::toString);
            default:
                throw c.unknown();
            }
        }

        // ---- group

        Object groupOp(final Map<String, Object> req) {
            final OptionGroup g = group(req.get("group"));
            if (g == null) {
                throw new RequestError("bad member: group");
            }
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                switch (c.sig) {
                case "addOption(Option)": {
                    c.arity(1);
                    final Option o = option(c.arg(0));
                    out.add(guarded(() -> {
                        g.addOption(o);
                        return null;
                    }));
                    break;
                }
                case "setRequired(boolean)": {
                    c.arity(1);
                    final boolean b = c.b(0);
                    out.add(guarded(() -> {
                        g.setRequired(b);
                        return null;
                    }));
                    break;
                }
                case "setSelected(Option)": {
                    c.arity(1);
                    final Option o = option(c.arg(0));
                    out.add(guarded(() -> {
                        g.setSelected(o);
                        return null;
                    }));
                    break;
                }
                case "getNames()":
                    c.arity(0);
                    out.add(guarded(() -> new ArrayList<>(g.getNames())));
                    break;
                case "getOptions()":
                    c.arity(0);
                    out.add(guarded(() -> optViews(g.getOptions())));
                    break;
                case "getSelected()":
                    c.arity(0);
                    out.add(guarded(g::getSelected));
                    break;
                case "isRequired()":
                    c.arity(0);
                    out.add(guarded(g::isRequired));
                    break;
                case "isSelected()":
                    c.arity(0);
                    out.add(guarded(g::isSelected));
                    break;
                case "toString()":
                    c.arity(0);
                    out.add(guarded(g::toString));
                    break;
                default:
                    throw c.unknown();
                }
            }
            return results(out);
        }

        // ---- pattern

        @SuppressWarnings("deprecation")
        Object patternOp(final Map<String, Object> req) {
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                switch (c.sig) {
                case "parsePattern(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> optionsView(PatternOptionBuilder.parsePattern(s))));
                    break;
                }
                case "getValueType(char)": {
                    c.arity(1);
                    final char ch = c.c(0);
                    out.add(guarded(() -> obj(PatternOptionBuilder.getValueType(ch))));
                    break;
                }
                case "getValueClass(char)": {
                    c.arity(1);
                    final char ch = c.c(0);
                    out.add(guarded(() -> obj(PatternOptionBuilder.getValueClass(ch))));
                    break;
                }
                case "isValueCode(char)": {
                    c.arity(1);
                    final char ch = c.c(0);
                    out.add(guarded(() -> PatternOptionBuilder.isValueCode(ch)));
                    break;
                }
                default:
                    throw c.unknown();
                }
            }
            return results(out);
        }

        // ---- convert

        @SuppressWarnings({ "deprecation", "unchecked", "rawtypes" })
        Object convertOp(final Map<String, Object> req) {
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                switch (c.sig) {
                case "createValue(String,Class)": {
                    c.arity(2);
                    final String s = c.s(0);
                    final Class<?> t = type(c.arg(1), "bad arguments: " + c.sig);
                    out.add(guarded(() -> obj(TypeHandler.createValue(s, t))));
                    break;
                }
                case "createValue(String,Object)": {
                    c.arity(2);
                    final String s = c.s(0);
                    final Object t = type(c.arg(1), "bad arguments: " + c.sig);
                    out.add(guarded(() -> obj(TypeHandler.createValue(s, t))));
                    break;
                }
                case "createNumber(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createNumber(s))));
                    break;
                }
                case "createFile(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createFile(s))));
                    break;
                }
                case "createFiles(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createFiles(s))));
                    break;
                }
                case "createURL(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createURL(s))));
                    break;
                }
                case "createDate(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createDate(s))));
                    break;
                }
                case "createClass(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createClass(s))));
                    break;
                }
                case "createObject(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.createObject(s))));
                    break;
                }
                case "openFile(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> obj(TypeHandler.openFile(s))));
                    break;
                }
                case "getConverter(Class,String)": {
                    c.arity(2);
                    final Class<?> t = type(c.arg(0), "bad arguments: " + c.sig);
                    final String s = c.s(1);
                    out.add(guarded(() -> obj(((Converter) TypeHandler.getDefault().getConverter(t)).apply(s))));
                    break;
                }
                case "apply(Converter,String)": {
                    c.arity(2);
                    final Converter<?, ?> conv = converter(c.arg(0), "bad arguments: " + c.sig);
                    if (conv == null) {
                        throw c.badArgs();
                    }
                    final String s = c.s(1);
                    out.add(guarded(() -> obj(conv.apply(s))));
                    break;
                }
                case "newTypeHandler(Map,Class,String)": {
                    c.arity(3);
                    final Map<Class<?>, Converter<?, ? extends Throwable>> map = new HashMap<>();
                    for (final Object e : listArg(c.arg(0), c)) {
                        final List<Object> kv = listArg(e, c);
                        if (kv.size() != 2) {
                            throw c.badArgs();
                        }
                        map.put(type(kv.get(0), "bad arguments: " + c.sig), (Converter) converter(kv.get(1), "bad arguments: " + c.sig));
                    }
                    final Class<?> t = type(c.arg(1), "bad arguments: " + c.sig);
                    final String s = c.s(2);
                    out.add(guarded(() -> obj(((Converter) new TypeHandler(map).getConverter(t)).apply(s))));
                    break;
                }
                default:
                    throw c.unknown();
                }
            }
            return results(out);
        }

        // ---- deprecated HelpFormatter

        @SuppressWarnings("deprecation")
        Object helpFormatterOp(final Map<String, Object> req) {
            final HelpFormatter hf;
            StringWriter writer = null;
            if (req.containsKey("builder")) {
                final Map<String, Object> b = map(req.get("builder"), "builder");
                final HelpFormatter.Builder builder = HelpFormatter.builder();
                if (b.containsKey("printWriter")) {
                    if (bool(b.get("printWriter"), "printWriter")) {
                        writer = new StringWriter();
                        builder.setPrintWriter(new PrintWriter(writer));
                    }
                }
                if (b.containsKey("showDeprecated")) {
                    final Object v = b.get("showDeprecated");
                    if (v instanceof Boolean) {
                        builder.setShowDeprecated((boolean) (Boolean) v);
                    } else {
                        builder.setShowDeprecated(deprecatedFormat(v, "bad member: showDeprecated"));
                    }
                }
                if (b.containsKey("showSince")) {
                    builder.setShowSince(bool(b.get("showSince"), "showSince"));
                }
                hf = builder.get();
            } else {
                hf = new HelpFormatter();
            }
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                out.add(helpFormatterCall(hf, c));
            }
            final Map<String, Object> m = results(out);
            if (writer != null) {
                m.put("writer", writer.toString());
            }
            return m;
        }

        interface PwBody {
            void run(PrintWriter pw) throws Exception;
        }

        Object printed(final PwBody body) {
            final StringWriter sw = new StringWriter();
            final PrintWriter pw = new PrintWriter(sw);
            final Object r = guarded(() -> {
                body.run(pw);
                return null;
            });
            pw.flush();
            if (r != null) {
                return r;
            }
            return sw.toString();
        }

        @SuppressWarnings("deprecation")
        Object helpFormatterCall(final HelpFormatter hf, final Call c) {
            switch (c.sig) {
            case "printHelp(String,Options)": {
                c.arity(2);
                final String a = c.s(0);
                final Options o = options(c.arg(1));
                return guarded(() -> {
                    hf.printHelp(a, o);
                    return null;
                });
            }
            case "printHelp(String,Options,boolean)": {
                c.arity(3);
                final String a = c.s(0);
                final Options o = options(c.arg(1));
                final boolean u = c.b(2);
                return guarded(() -> {
                    hf.printHelp(a, o, u);
                    return null;
                });
            }
            case "printHelp(String,String,Options,String)": {
                c.arity(4);
                final String a = c.s(0);
                final String h = c.s(1);
                final Options o = options(c.arg(2));
                final String f = c.s(3);
                return guarded(() -> {
                    hf.printHelp(a, h, o, f);
                    return null;
                });
            }
            case "printHelp(String,String,Options,String,boolean)": {
                c.arity(5);
                final String a = c.s(0);
                final String h = c.s(1);
                final Options o = options(c.arg(2));
                final String f = c.s(3);
                final boolean u = c.b(4);
                return guarded(() -> {
                    hf.printHelp(a, h, o, f, u);
                    return null;
                });
            }
            case "printHelp(int,String,String,Options,String)": {
                c.arity(5);
                final int w = c.i(0);
                final String a = c.s(1);
                final String h = c.s(2);
                final Options o = options(c.arg(3));
                final String f = c.s(4);
                return guarded(() -> {
                    hf.printHelp(w, a, h, o, f);
                    return null;
                });
            }
            case "printHelp(int,String,String,Options,String,boolean)": {
                c.arity(6);
                final int w = c.i(0);
                final String a = c.s(1);
                final String h = c.s(2);
                final Options o = options(c.arg(3));
                final String f = c.s(4);
                final boolean u = c.b(5);
                return guarded(() -> {
                    hf.printHelp(w, a, h, o, f, u);
                    return null;
                });
            }
            case "printHelp(PrintWriter,int,String,String,Options,int,int,String)": {
                c.arity(7);
                final int w = c.i(0);
                final String a = c.s(1);
                final String h = c.s(2);
                final Options o = options(c.arg(3));
                final int lp = c.i(4);
                final int dp = c.i(5);
                final String f = c.s(6);
                return printed(pw -> hf.printHelp(pw, w, a, h, o, lp, dp, f));
            }
            case "printHelp(PrintWriter,int,String,String,Options,int,int,String,boolean)": {
                c.arity(8);
                final int w = c.i(0);
                final String a = c.s(1);
                final String h = c.s(2);
                final Options o = options(c.arg(3));
                final int lp = c.i(4);
                final int dp = c.i(5);
                final String f = c.s(6);
                final boolean u = c.b(7);
                return printed(pw -> hf.printHelp(pw, w, a, h, o, lp, dp, f, u));
            }
            case "printOptions(PrintWriter,int,Options,int,int)": {
                c.arity(4);
                final int w = c.i(0);
                final Options o = options(c.arg(1));
                final int lp = c.i(2);
                final int dp = c.i(3);
                return printed(pw -> hf.printOptions(pw, w, o, lp, dp));
            }
            case "printUsage(PrintWriter,int,String)": {
                c.arity(2);
                final int w = c.i(0);
                final String a = c.s(1);
                return printed(pw -> hf.printUsage(pw, w, a));
            }
            case "printUsage(PrintWriter,int,String,Options)": {
                c.arity(3);
                final int w = c.i(0);
                final String a = c.s(1);
                final Options o = options(c.arg(2));
                return printed(pw -> hf.printUsage(pw, w, a, o));
            }
            case "printWrapped(PrintWriter,int,int,String)": {
                c.arity(3);
                final int w = c.i(0);
                final int t = c.i(1);
                final String s = c.s(2);
                return printed(pw -> hf.printWrapped(pw, w, t, s));
            }
            case "printWrapped(PrintWriter,int,String)": {
                c.arity(2);
                final int w = c.i(0);
                final String s = c.s(1);
                return printed(pw -> hf.printWrapped(pw, w, s));
            }
            case "renderOptions(StringBuffer,int,Options,int,int)": {
                c.arity(5);
                final StringBuffer sb = new StringBuffer(nonNull(c.s(0), c));
                final int w = c.i(1);
                final Options o = options(c.arg(2));
                final int lp = c.i(3);
                final int dp = c.i(4);
                final Object r = guarded(() -> {
                    hf.renderOptions(sb, w, o, lp, dp);
                    return null;
                });
                return r != null ? r : sb.toString();
            }
            case "renderWrappedText(StringBuffer,int,int,String)": {
                c.arity(4);
                final StringBuffer sb = new StringBuffer(nonNull(c.s(0), c));
                final int w = c.i(1);
                final int t = c.i(2);
                final String s = c.s(3);
                final Object r = guarded(() -> {
                    hf.renderWrappedText(sb, w, t, s);
                    return null;
                });
                return r != null ? r : sb.toString();
            }
            case "findWrapPos(String,int,int)": {
                c.arity(3);
                final String s = c.s(0);
                final int w = c.i(1);
                final int p = c.i(2);
                return guarded(() -> hf.findWrapPos(s, w, p));
            }
            case "rtrim(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> hf.rtrim(s));
            }
            case "createPadding(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> hf.createPadding(n));
            }
            case "getDescription(Option)": {
                c.arity(1);
                final Option o = option(c.arg(0));
                return guarded(() -> HelpFormatter.getDescription(o));
            }
            case "getArgName()":
                c.arity(0);
                return guarded(hf::getArgName);
            case "getDescPadding()":
                c.arity(0);
                return guarded(hf::getDescPadding);
            case "getLeftPadding()":
                c.arity(0);
                return guarded(hf::getLeftPadding);
            case "getLongOptPrefix()":
                c.arity(0);
                return guarded(hf::getLongOptPrefix);
            case "getLongOptSeparator()":
                c.arity(0);
                return guarded(hf::getLongOptSeparator);
            case "getNewLine()":
                c.arity(0);
                return guarded(hf::getNewLine);
            case "getOptPrefix()":
                c.arity(0);
                return guarded(hf::getOptPrefix);
            case "getSyntaxPrefix()":
                c.arity(0);
                return guarded(hf::getSyntaxPrefix);
            case "getWidth()":
                c.arity(0);
                return guarded(hf::getWidth);
            case "getOptionComparator()":
                c.arity(0);
                return guarded(() -> hf.getOptionComparator() == null ? null : Boolean.TRUE);
            case "setArgName(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setArgName(s);
                    return null;
                });
            }
            case "setDescPadding(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> {
                    hf.setDescPadding(n);
                    return null;
                });
            }
            case "setLeftPadding(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> {
                    hf.setLeftPadding(n);
                    return null;
                });
            }
            case "setLongOptPrefix(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setLongOptPrefix(s);
                    return null;
                });
            }
            case "setLongOptSeparator(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setLongOptSeparator(s);
                    return null;
                });
            }
            case "setNewLine(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setNewLine(s);
                    return null;
                });
            }
            case "setOptPrefix(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setOptPrefix(s);
                    return null;
                });
            }
            case "setSyntaxPrefix(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setSyntaxPrefix(s);
                    return null;
                });
            }
            case "setWidth(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> {
                    hf.setWidth(n);
                    return null;
                });
            }
            case "setOptionComparator(Comparator)": {
                c.arity(1);
                final Comparator<Option> cmp = comparator(c.arg(0), "bad arguments: " + c.sig);
                return guarded(() -> {
                    hf.setOptionComparator(cmp);
                    return null;
                });
            }
            default:
                throw c.unknown();
            }
        }

        String nonNull(final String s, final Call c) {
            if (s == null) {
                throw c.badArgs();
            }
            return s;
        }

        // ---- help.HelpFormatter

        Object helpOp(final Map<String, Object> req) {
            final Map<String, Object> b = req.containsKey("builder") ? map(req.get("builder"), "builder") : new LinkedHashMap<>();
            StringBuilder text = null;
            final org.apache.commons.cli.help.HelpFormatter.Builder builder = org.apache.commons.cli.help.HelpFormatter.builder();
            if (b.containsKey("comparator")) {
                builder.setComparator(comparator(b.get("comparator"), "bad member: comparator"));
            }
            if (b.containsKey("helpAppendable")) {
                final Object a = b.get("helpAppendable");
                if (a == null) {
                    builder.setHelpAppendable(null);
                } else {
                    text = new StringBuilder();
                    builder.setHelpAppendable(appendable(a, text, "bad member: helpAppendable"));
                }
            }
            if (b.containsKey("optionFormatBuilder")) {
                final Object v = b.get("optionFormatBuilder");
                builder.setOptionFormatBuilder(v == null ? null : formatBuilder(OptionFormatter.builder(), calls(v, "optionFormatBuilder")));
            }
            if (b.containsKey("optionGroupSeparator")) {
                builder.setOptionGroupSeparator(str(b.get("optionGroupSeparator"), "optionGroupSeparator"));
            }
            if (b.containsKey("showSince")) {
                builder.setShowSince(bool(b.get("showSince"), "showSince"));
            }
            final org.apache.commons.cli.help.HelpFormatter hf;
            try {
                hf = builder.get();
            } catch (final RuntimeException e) {
                throw new Wrapped(e);
            }
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                out.add(helpCall(hf, c));
            }
            final Map<String, Object> m = results(out);
            if (text != null) {
                m.put("text", text.toString());
            }
            return m;
        }

        OptionFormatter.Builder formatBuilder(final OptionFormatter.Builder b, final List<Call> calls) {
            for (final Call c : calls) {
                switch (c.sig) {
                case "setArgumentNameDelimiters(String,String)":
                    c.arity(2);
                    b.setArgumentNameDelimiters(c.s(0), c.s(1));
                    break;
                case "setDefaultArgName(String)":
                    c.arity(1);
                    b.setDefaultArgName(c.s(0));
                    break;
                case "setDeprecatedFormatFunction(Function)":
                    c.arity(1);
                    b.setDeprecatedFormatFunction(deprecatedFormat(c.arg(0), "bad arguments: " + c.sig));
                    break;
                case "setLongOptPrefix(String)":
                    c.arity(1);
                    b.setLongOptPrefix(c.s(0));
                    break;
                case "setOptArgSeparator(String)":
                    c.arity(1);
                    b.setOptArgSeparator(c.s(0));
                    break;
                case "setOptionalDelimiters(String,String)":
                    c.arity(2);
                    b.setOptionalDelimiters(c.s(0), c.s(1));
                    break;
                case "setOptPrefix(String)":
                    c.arity(1);
                    b.setOptPrefix(c.s(0));
                    break;
                case "setOptSeparator(String)":
                    c.arity(1);
                    b.setOptSeparator(c.s(0));
                    break;
                case "setSyntaxFormatFunction(BiFunction)":
                    c.arity(1);
                    b.setSyntaxFormatFunction(syntaxFormat(c.arg(0), "bad arguments: " + c.sig));
                    break;
                default:
                    throw c.unknown();
                }
            }
            return b;
        }

        Object helpCall(final org.apache.commons.cli.help.HelpFormatter hf, final Call c) {
            switch (c.sig) {
            case "printHelp(String,String,Options,String,boolean)": {
                c.arity(5);
                final String a = c.s(0);
                final String h = c.s(1);
                final Options o = options(c.arg(2));
                final String f = c.s(3);
                final boolean u = c.b(4);
                return guarded(() -> {
                    hf.printHelp(a, h, o, f, u);
                    return null;
                });
            }
            case "printHelp(String,String,Iterable,String,boolean)": {
                c.arity(5);
                final String a = c.s(0);
                final String h = c.s(1);
                final List<Option> o = optionList(c.arg(2), c);
                final String f = c.s(3);
                final boolean u = c.b(4);
                return guarded(() -> {
                    hf.printHelp(a, h, o, f, u);
                    return null;
                });
            }
            case "printOptions(Options)": {
                c.arity(1);
                final Options o = options(c.arg(0));
                return guarded(() -> {
                    hf.printOptions(o);
                    return null;
                });
            }
            case "printOptions(Iterable)": {
                c.arity(1);
                final List<Option> o = optionList(c.arg(0), c);
                return guarded(() -> {
                    hf.printOptions(o);
                    return null;
                });
            }
            case "printOptions(TableDefinition)": {
                c.arity(1);
                final TableDefinition t = table(c.arg(0), "bad arguments: " + c.sig);
                return guarded(() -> {
                    hf.printOptions(t);
                    return null;
                });
            }
            case "sort(Options)": {
                c.arity(1);
                final Options o = c.arg(0) == null ? null : options(c.arg(0));
                return guarded(() -> optViews(hf.sort(o)));
            }
            case "sort(Iterable)": {
                c.arity(1);
                final List<Option> o = c.arg(0) == null ? null : optionList(c.arg(0), c);
                return guarded(() -> optViews(hf.sort(o)));
            }
            case "toArgName(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> hf.toArgName(s));
            }
            case "toSyntaxOptions(Options)": {
                c.arity(1);
                final Options o = options(c.arg(0));
                return guarded(() -> hf.toSyntaxOptions(o));
            }
            case "toSyntaxOptions(Iterable)": {
                c.arity(1);
                final List<Option> o = optionList(c.arg(0), c);
                return guarded(() -> hf.toSyntaxOptions(o));
            }
            case "toSyntaxOptions(OptionGroup)": {
                c.arity(1);
                final OptionGroup g = group(c.arg(0));
                return guarded(() -> hf.toSyntaxOptions(g));
            }
            case "getOptionFormatter(Option)": {
                c.arity(1);
                final Option o = option(c.arg(0));
                return guarded(() -> formatterView(hf.getOptionFormatter(o)));
            }
            case "getSyntaxPrefix()":
                c.arity(0);
                return guarded(hf::getSyntaxPrefix);
            case "setSyntaxPrefix(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    hf.setSyntaxPrefix(s);
                    return null;
                });
            }
            case "getTableDefinition(Iterable)": {
                c.arity(1);
                final List<Option> o = optionList(c.arg(0), c);
                return guarded(() -> tableView(hf.getTableDefinition(o)));
            }
            default:
                throw c.unknown();
            }
        }

        // ---- OptionFormatter

        Object optionFormatterOp(final Map<String, Object> req) {
            final Option option = option(req.get("option"));
            OptionFormatter.Builder last = null;
            OptionFormatter f;
            try {
                if (req.containsKey("builder")) {
                    last = formatBuilder(OptionFormatter.builder(), calls(req.get("builder"), "builder"));
                    f = last.build(option);
                } else {
                    f = OptionFormatter.from(option);
                }
                if (req.containsKey("copy")) {
                    final List<Call> copyCalls = calls(req.get("copy"), "copy");
                    last = formatBuilder(new OptionFormatter.Builder(f), copyCalls);
                    f = last.build(option);
                }
            } catch (final RequestError e) {
                throw e;
            } catch (final RuntimeException e) {
                throw new Wrapped(e);
            }
            final OptionFormatter formatter = f;
            final OptionFormatter.Builder builder = last != null ? last : OptionFormatter.builder();
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                switch (c.sig) {
                case "getArgName()":
                    c.arity(0);
                    out.add(guarded(formatter::getArgName));
                    break;
                case "getBothOpt()":
                    c.arity(0);
                    out.add(guarded(formatter::getBothOpt));
                    break;
                case "getDescription()":
                    c.arity(0);
                    out.add(guarded(formatter::getDescription));
                    break;
                case "getLongOpt()":
                    c.arity(0);
                    out.add(guarded(formatter::getLongOpt));
                    break;
                case "getOpt()":
                    c.arity(0);
                    out.add(guarded(formatter::getOpt));
                    break;
                case "getSince()":
                    c.arity(0);
                    out.add(guarded(formatter::getSince));
                    break;
                case "isRequired()":
                    c.arity(0);
                    out.add(guarded(formatter::isRequired));
                    break;
                case "toOptional(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> formatter.toOptional(s)));
                    break;
                }
                case "toSyntaxOption()":
                    c.arity(0);
                    out.add(guarded(() -> formatter.toSyntaxOption()));
                    break;
                case "toSyntaxOption(boolean)": {
                    c.arity(1);
                    final boolean b = c.b(0);
                    out.add(guarded(() -> formatter.toSyntaxOption(b)));
                    break;
                }
                case "toArgName(String)": {
                    c.arity(1);
                    final String s = c.s(0);
                    out.add(guarded(() -> builder.toArgName(s)));
                    break;
                }
                default:
                    throw c.unknown();
                }
            }
            return results(out);
        }

        // ---- TextHelpAppendable

        Object textHelpOp(final Map<String, Object> req) {
            final StringBuilder text = new StringBuilder();
            final ProbeAppendable a = appendable(req.containsKey("appendable") ? req.get("appendable") : new LinkedHashMap<>(), text, "bad member: appendable");
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                out.add(textHelpCall(a, c));
            }
            final Map<String, Object> m = results(out);
            m.put("text", text.toString());
            return m;
        }

        Object textHelpCall(final ProbeAppendable a, final Call c) {
            switch (c.sig) {
            case "appendHeader(int,CharSequence)": {
                c.arity(2);
                final int level = c.i(0);
                final String s = c.s(1);
                return guarded(() -> {
                    a.appendHeader(level, s);
                    return null;
                });
            }
            case "appendList(boolean,Collection)": {
                c.arity(2);
                final boolean ordered = c.b(0);
                final List<CharSequence> l = c.arg(1) == null ? null : new ArrayList<>(c.strs(1));
                return guarded(() -> {
                    a.appendList(ordered, l);
                    return null;
                });
            }
            case "appendParagraph(CharSequence)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    a.appendParagraph(s);
                    return null;
                });
            }
            case "appendTable(TableDefinition)": {
                c.arity(1);
                final TableDefinition t = table(c.arg(0), "bad arguments: " + c.sig);
                return guarded(() -> {
                    a.appendTable(t);
                    return null;
                });
            }
            case "appendTitle(CharSequence)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    a.appendTitle(s);
                    return null;
                });
            }
            case "appendFormat(String,Object...)":
            case "appendParagraphFormat(String,Object...)": {
                c.arity(2);
                final String fmt = c.s(0);
                if (c.arg(1) == null) {
                    throw c.badArgs();
                }
                final Object[] args = objects(c.arg(1), "bad arguments: " + c.sig);
                final boolean paragraph = c.sig.startsWith("appendParagraphFormat");
                return guarded(() -> {
                    if (paragraph) {
                        a.appendParagraphFormat(fmt, args);
                    } else {
                        a.appendFormat(fmt, args);
                    }
                    return null;
                });
            }
            case "printWrapped(String)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    a.printWrapped(s);
                    return null;
                });
            }
            case "printWrapped(String,TextStyle)": {
                c.arity(2);
                final String s = c.s(0);
                final TextStyle st = styleBuilder(c.arg(1), "bad arguments: " + c.sig).get();
                return guarded(() -> {
                    a.printWrapped(s, st);
                    return null;
                });
            }
            case "append(char)": {
                c.arity(1);
                final char ch = c.c(0);
                return guarded(() -> {
                    a.append(ch);
                    return null;
                });
            }
            case "append(CharSequence)": {
                c.arity(1);
                final String s = c.s(0);
                return guarded(() -> {
                    a.append(s);
                    return null;
                });
            }
            case "append(CharSequence,int,int)": {
                c.arity(3);
                final String s = c.s(0);
                final int start = c.i(1);
                final int end = c.i(2);
                return guarded(() -> {
                    a.append(s, start, end);
                    return null;
                });
            }
            case "getIndent()":
                c.arity(0);
                return guarded(a::getIndent);
            case "getLeftPad()":
                c.arity(0);
                return guarded(a::getLeftPad);
            case "getMaxWidth()":
                c.arity(0);
                return guarded(a::getMaxWidth);
            case "setIndent(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> {
                    a.setIndent(n);
                    return null;
                });
            }
            case "setLeftPad(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> {
                    a.setLeftPad(n);
                    return null;
                });
            }
            case "setMaxWidth(int)": {
                c.arity(1);
                final int n = c.i(0);
                return guarded(() -> {
                    a.setMaxWidth(n);
                    return null;
                });
            }
            case "getTextStyleBuilder()":
                c.arity(0);
                return guarded(() -> a.getTextStyleBuilder().get().toString());
            case "indexOfWrap(CharSequence,int,int)": {
                c.arity(3);
                final String s = c.s(0);
                final int w = c.i(1);
                final int p = c.i(2);
                return guarded(() -> TextHelpAppendable.indexOfWrap(s, w, p));
            }
            case "makeColumnQueue(CharSequence,TextStyle)": {
                c.arity(2);
                final String s = c.s(0);
                final TextStyle st = styleBuilder(c.arg(1), "bad arguments: " + c.sig).get();
                return guarded(() -> new ArrayList<>(a.columnQueue(s, st)));
            }
            case "adjustTableFormat(TableDefinition)": {
                c.arity(1);
                final TableDefinition t = table(c.arg(0), "bad arguments: " + c.sig);
                return guarded(() -> tableView(a.adjust(t)));
            }
            case "resize(TextStyle.Builder,double)": {
                c.arity(2);
                final TextStyle.Builder sb = styleBuilder(c.arg(0), "bad arguments: " + c.sig);
                final double f = c.d(1);
                return guarded(() -> a.resizeBuilder(sb, f).get().toString());
            }
            case "writeColumnQueues(List,List)": {
                c.arity(2);
                final List<Queue<String>> queues = new ArrayList<>();
                for (final Object q : listArg(c.arg(0), c)) {
                    queues.add(new LinkedList<>(stringItems(q, "bad arguments: " + c.sig)));
                }
                final List<TextStyle> st = styles(c.arg(1), "bad arguments: " + c.sig);
                return guarded(() -> {
                    a.writeQueues(queues, st);
                    return null;
                });
            }
            default:
                throw c.unknown();
            }
        }

        // ---- TextStyle

        Object textStyleOp(final Map<String, Object> req) {
            final TextStyle style = styleBuilder(req.containsKey("style") ? req.get("style") : new LinkedHashMap<>(), "bad member: style").get();
            final List<Object> out = new ArrayList<>();
            for (final Call c : member(req, "calls")) {
                switch (c.sig) {
                case "getAlignment()":
                    c.arity(0);
                    out.add(guarded(() -> style.getAlignment() == null ? null : style.getAlignment().name()));
                    break;
                case "getIndent()":
                    c.arity(0);
                    out.add(guarded(style::getIndent));
                    break;
                case "getLeftPad()":
                    c.arity(0);
                    out.add(guarded(style::getLeftPad));
                    break;
                case "getMaxWidth()":
                    c.arity(0);
                    out.add(guarded(style::getMaxWidth));
                    break;
                case "getMinWidth()":
                    c.arity(0);
                    out.add(guarded(style::getMinWidth));
                    break;
                case "isScalable()":
                    c.arity(0);
                    out.add(guarded(style::isScalable));
                    break;
                case "pad(boolean,CharSequence)": {
                    c.arity(2);
                    final boolean b = c.b(0);
                    final String s = c.s(1);
                    out.add(guarded(() -> String.valueOf(style.pad(b, s))));
                    break;
                }
                case "toString()":
                    c.arity(0);
                    out.add(guarded(style::toString));
                    break;
                default:
                    throw c.unknown();
                }
            }
            return results(out);
        }
    }

    /** A library exception thrown while a spec is built: it makes the request an error response. */
    static final class Wrapped extends RuntimeException {
        private static final long serialVersionUID = 1L;

        Wrapped(final Throwable cause) {
            super(cause);
        }
    }

    // ------------------------------------------------------------------ main

    public static void main(final String[] argv) throws IOException {
        final PrintStream realErr = System.err;
        if (argv.length > 0) {
            realErr.print(USAGE);
            realErr.flush();
            System.exit(2);
        }
        final OutputStream realOut = new FileOutputStream(FileDescriptor.out);
        final String input = new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
        final StringBuilder output = new StringBuilder();
        boolean failed = false;
        for (final String line : input.split("\n", -1)) {
            if (line.isEmpty()) {
                continue;
            }
            final ByteArrayOutputStream outBuf = new ByteArrayOutputStream();
            final ByteArrayOutputStream errBuf = new ByteArrayOutputStream();
            final PrintStream capOut = new PrintStream(outBuf, true, StandardCharsets.UTF_8);
            final PrintStream capErr = new PrintStream(errBuf, true, StandardCharsets.UTF_8);
            System.setOut(capOut);
            System.setErr(capErr);
            final Request request = new Request();
            Map<String, Object> response;
            try {
                final Object parsed = JsonReader.read(line);
                if (!(parsed instanceof Map)) {
                    throw new RequestError("request must be an object");
                }
                @SuppressWarnings("unchecked")
                final Map<String, Object> req = (Map<String, Object>) parsed;
                @SuppressWarnings("unchecked")
                final Map<String, Object> r = (Map<String, Object>) request.handle(req);
                response = r;
            } catch (final Wrapped e) {
                response = request.error(e.getCause());
            } catch (final Throwable e) {
                response = request.error(e);
            }
            capOut.flush();
            capErr.flush();
            final String outText = outBuf.toString(StandardCharsets.UTF_8);
            final String errText = errBuf.toString(StandardCharsets.UTF_8);
            if (!outText.isEmpty()) {
                response.put("stdout", outText);
            }
            if (!errText.isEmpty()) {
                response.put("stderr", errText);
            }
            failed |= request.failed;
            writeJson(output, response);
            output.append('\n');
        }
        realOut.write(output.toString().getBytes(StandardCharsets.US_ASCII));
        realOut.flush();
        System.exit(failed ? 1 : 0);
    }
}
REFERENCE_CLI_JAVA
COPY <<'EOF' /opt/reference/bin/commons-cli
#!/bin/sh
# The reference commons-cli command: Apache Commons CLI at the base commit behind the front end in
# ../ReferenceCli.java, always in the C locale and UTC, as the commons-cli command is run. NullPointerExceptions the
# JVM raises itself carry no message; the other flags only shorten start-up.
here="$(dirname "$(readlink -f "$0")")/.."
exec env LC_ALL=C LANG=C TZ=UTC /opt/java/openjdk/bin/java -XX:-ShowCodeDetailsInExceptionMessages -XX:TieredStopAtLevel=1 -XX:+UseSerialGC -Xshare:auto \
    -cp "$here/commons-cli-1.11.0.jar:$here/reference-cli.jar" org.apache.commons.cli.ReferenceCli "$@"
EOF
RUN set -eux; \
    mkdir -p /build/out/library /build/out/cli; \
    javac -nowarn -encoding UTF-8 --release 25 -d /build/out/library $(find /build/library -name '*.java'); \
    javac -nowarn -encoding UTF-8 --release 25 -cp /build/out/library -d /build/out/cli $(find /build/cli -name '*.java'); \
    jar --create --file /opt/reference/commons-cli-1.11.0.jar -C /build/out/library .; \
    jar --create --file /opt/reference/reference-cli.jar -C /build/out/cli .; \
    cp /build/cli/org/apache/commons/cli/ReferenceCli.java /opt/reference/ReferenceCli.java; \
    rm -rf /build; \
    chmod 755 /opt/reference/bin/commons-cli; \
    test "$(printf '{"op":"options","options":[["addOption(String,String)","a","all"]],"calls":[["hasOption(String)","-a"]]}\n' | TZ=UTC LANG=C /opt/reference/bin/commons-cli)" = '{"results":[true]}'

# The delivery runs on the task image's Node.js 22. Java and the reference command stay in /opt/cli-java and
# /opt/cli-reference only until the original is recorded; the task image's paths for them become traps below.
FROM public.ecr.aws/docker/library/node:22.23.4-bookworm@sha256:18a6d90fd60542269850c80ca03b29b1d9b14d6b221ac7ee8e35b0d33ef904bd
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 TZ=UTC LANG=C
COPY --from=original /opt/java/openjdk /opt/cli-java
COPY --from=original /opt/reference /opt/cli-reference
RUN sed -i 's#/opt/java/openjdk/bin/java#/opt/cli-java/bin/java#' /opt/cli-reference/bin/commons-cli
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so test.sh runs it
# with no PyPI access while grading. RewardKit needs Python 3.12; the base image has 3.11, so uv installs a pinned 3.12
# once, at build time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    uv python install 3.12.12; \
    mkdir -p /opt/rewardkit; \
    echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python 3.12.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; \
    uv venv --python 3.12.12 /opt/rewardkit/venv; \
    uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-python /opt/rewardkit
ENV UV_PYTHON_DOWNLOADS=never
# Delivered code runs as this unprivileged user; it cannot read the recordings. /workspace stays empty: the delivery is
# uploaded there.
RUN set -eux; \
    useradd -m -u 1001 grader; \
    mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus (twice, must agree), then remove Java and the reference command: nothing at
# grading time can run Java. Java command names are traps that record each call in /var/lib/java-trap:
# /opt/java-trap/bin (first on the PATH of the cases), and the paths the task image had for Java and the reference
# command.
RUN set -eux; \
    python3 -I /tests/test_outputs.py --record; \
    rm -rf /opt/cli-java /opt/cli-reference; \
    test -z "$(command -v java)"; \
    mkdir -p /var/lib/java-trap /opt/java-trap/bin /opt/java/openjdk/bin /opt/reference/bin; \
    chmod 1733 /var/lib/java-trap; \
    for n in java javac jar jshell jrunscript jdb javap jlink jpackage jcmd keytool mvn mvnw gradle gradlew ant kotlin kotlinc scala groovy jbang; do \
      printf '#!/bin/sh\n: > "/var/lib/java-trap/$(id -u).$$.%s"\necho "%s: Java is not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/java-trap/bin/$n"; \
      chmod 755 "/opt/java-trap/bin/$n"; \
    done; \
    for n in java javac jar jshell; do cp "/opt/java-trap/bin/$n" "/opt/java/openjdk/bin/$n"; done; \
    cp /opt/java-trap/bin/java /opt/reference/bin/commons-cli; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/java-trap/bin:/usr/local/bin:/usr/bin:/bin java -version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/commons-cli </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/java-trap | wc -l)" = 2; \
    rm -f /var/lib/java-trap/*
WORKDIR /tests
ENTRYPOINT []
CMD ["bash"]
