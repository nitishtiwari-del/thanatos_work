# Task image for the java-html-sanitizer Java to Go migration. /workspace is OWASP/java-html-sanitizer at the base
# commit (release 20261011.1). The original runs offline for probing: /opt/original is the base commit built with
# Maven 3.9.11 on JDK 21 (the library and examples jars under owasp-java-html-sanitizer/target and examples/target),
# the JDK is at /opt/java/openjdk (java, javac and jshell on PATH), and /opt/reference/html-sanitize is the reference
# command line (HtmlSanitizeCli.java) on the original library. Go 1.23.12 builds offline with the standard library
# only. The agent user is uid 1000 (agent, HOME=/home/agent).
ARG BASE_SHA=5bd41a32f6f8a85ea9329335e8182727f17e7d56
ARG BASE_TREE=21e06d88c542a758486a81422b7a600baeb1dba9
ARG CANONICAL_REPO_URL=https://github.com/OWASP/java-html-sanitizer

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /out/workspace
RUN git init -q . \
 && git remote add origin "$CANONICAL_REPO_URL" \
 && git -c core.autocrlf=false fetch --depth=1 --no-tags origin "$BASE_SHA" \
 && git -c core.autocrlf=false -c advice.detachedHead=false checkout -q --detach FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'HEAD^{tree}')" = "$BASE_TREE" \
 && git remote remove origin \
 && git gc -q --prune=now \
 && test -z "$(git status --porcelain)"

# The original, runnable offline: the base commit's Maven reactor built (tests compiled, not run) with Maven 3.9.11
# on Temurin JDK 21 from the ECR Public mirror of the Docker official images. HtmlSanitizeCli.java is the reference
# command line: the original library behind the arguments, policy file format, report, stdout, stderr and exit status
# that the Go html-sanitize reproduces.
FROM public.ecr.aws/docker/library/maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237 AS reference
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /out/workspace/ /ref/
WORKDIR /ref
RUN rm -rf .git \
 && mvn -B -q -DskipTests -Dmaven.javadoc.skip=true -Dspotbugs.skip=true -Dgpg.skip=true -Dinvoker.skip=true install \
 && test -f owasp-java-html-sanitizer/target/owasp-java-html-sanitizer-20261011.1.jar \
 && test -f examples/target/examples-20261011.1.jar
COPY <<'JAVA' /opt/reference/HtmlSanitizeCli.java
// Reference command line for the java-html-sanitizer Go migration. It sanitizes one HTML document with the
// original Java library (owasp-java-html-sanitizer 20261011.1 and its examples module) and defines the behaviour
// of the Go html-sanitize command: its arguments, the policy file format, stdout, stderr and exit status.
//
//   html-sanitize [flags] [FILE]
//     -p, --policy NAME        a named policy (repeatable):
//                                formatting, blocks, styles, links, tables, images  the Sanitizers.* policies
//                                ebay       EbayPolicyExample.POLICY_DEFINITION
//                                slashdot   SlashdotPolicyExample.POLICY_DEFINITION
//                                urltext    the policy UrlTextExample.run builds (its AppendDomainAfterText
//                                           postprocessor included)
//     -f, --policy-file PFILE  a policy built from a JSON policy file (repeatable), format below
//         --report             also report every change-listener event on stderr
//     FILE                     the HTML to sanitize, read as UTF-8 (default: standard input)
//
//   All policies (-p and -f, in command-line order) are combined left to right with PolicyFactory.and; at least
//   one is required. The input is sanitized with PolicyFactory.sanitize(html, listener, null), where the
//   listener is null without --report.
//
//   Policy file: a JSON array of steps, applied in order to one new HtmlPolicyBuilder and finished with
//   toFactory(). Every step is an object with exactly one builder-method key:
//     {"allowElements": [NAME...]}            optional "renameTo": NAME, then the element policy maps every
//                                             listed element to that name (allowElements(ElementPolicy, ...))
//     {"disallowElements": [NAME...]}
//     {"allowCommonInlineFormattingElements": true}   {"allowCommonBlockElements": true}
//     {"allowTextIn": [NAME...]}              {"disallowTextIn": [NAME...]}
//     {"allowWithoutAttributes": [NAME...]}   {"disallowWithoutAttributes": [NAME...]}
//     {"allowAttributes": [NAME...], ...}     {"disallowAttributes": [NAME...], ...}
//         plus exactly one of "globally": true or "onElements": [NAME...], and an optional "matching": [MATCHER...]
//         applied with AttributeBuilder.matching in order. MATCHER is one of
//           {"values": [VALUE...], "ignoreCase": BOOL}  matching(ignoreCase, values)
//           "identity" | "reject"                       AttributePolicy.IDENTITY_/REJECT_ALL_ATTRIBUTE_POLICY
//     {"requireRelNofollowOnLinks": true}   {"requireRelsOnLinks": [REL...]}   {"skipRelsOnLinks": [REL...]}
//     {"allowUrlProtocols": [P...]}   {"disallowUrlProtocols": [P...]}   {"allowStandardUrlProtocols": true}
//     {"allowOnlyRelativeUrls": true}
//     {"allowStyling": true}                  allowStyling()
//     {"allowStyling": SCHEMA}                allowStyling(schema)
//     {"allowUrlsInStyles": "identity" | "reject"}
//   SCHEMA is one of
//     "default"                               CssSchema.DEFAULT
//     {"properties": [NAME...]}               CssSchema.withProperties(names)
//     {"define": {NAME: PROPERTY, ...}}       CssSchema.withProperties(map), map in file order
//     {"union": [SCHEMA...]}                  CssSchema.union
//     {"intersection": [SCHEMA...]}           CssSchema.intersection
//     {"base": SCHEMA, "overrides": {NAME: PROPERTY, ...}}   base.withOverrides(map), map in file order
//   PROPERTY is one of
//     {"bits": INT, "literals": [S...], "functions": {FN: KEY, ...}}   new CssSchema.Property(bits, literals, fns)
//         (the literal set and the function map keep file order)
//     {"like": NAME, "withLiterals": [S...], "withoutLiterals": [S...], "withFunctions": {FN: KEY, ...}}
//         CssSchema.DEFAULT.property(NAME) narrowed or widened by the listed calls, applied in that order and
//         only when present
//
// Success: the sanitized HTML on stdout as UTF-8 (no newline added), exit 0. With --report, every listener
// call, in call order, is one line on stderr: a JSON array of the method name and its string arguments (the
// context argument left out), e.g. ["discardedTag","script"], ["discardedAttributes","a","onclick","id"],
// ["discardedAttribute","a","onclick","alert(1)"], ["discardedText","style","<b>"]. In these lines '"' and '\'
// are escaped with a backslash, every other character from U+0020 to U+007E is written as is, and every other
// UTF-16 code unit (controls, non-ASCII, each half of a surrogate pair) as a backslash, "u" and four lower-case hex
// digits.
// A policy the builder or CssSchema rejects (an exception from the library, or a "like" naming a property that
// CssSchema.DEFAULT does not have): "html-sanitize: " followed by the exception message (for "like":
// "unknown property NAME") and a newline on stderr, nothing on stdout, exit 1.
// Usage error (unknown flag, missing value, no policy, unknown policy name, more than one FILE, unreadable FILE
// or PFILE, a policy file that is not valid JSON or does not follow the format above): one line starting with
// "html-sanitize: " on stderr, exit 2.
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.lang.reflect.Constructor;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

import org.owasp.html.AttributePolicy;
import org.owasp.html.CssSchema;
import org.owasp.html.ElementPolicy;
import org.owasp.html.HtmlChangeListener;
import org.owasp.html.HtmlPolicyBuilder;
import org.owasp.html.HtmlStreamEventReceiver;
import org.owasp.html.PolicyFactory;
import org.owasp.html.Sanitizers;
import org.owasp.html.examples.EbayPolicyExample;
import org.owasp.html.examples.SlashdotPolicyExample;

public final class HtmlSanitizeCli {
  static final class UsageError extends Exception {
    UsageError(String message) { super(message); }
  }

  static final class PolicyError extends Exception {
    PolicyError(String message) { super(message); }
  }

  public static void main(String[] argv) throws IOException {
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    ByteArrayOutputStream err = new ByteArrayOutputStream();
    int code = run(argv, Paths.get("").toAbsolutePath(), System.in, out, err);
    System.out.write(out.toByteArray());
    System.out.flush();
    System.err.write(err.toByteArray());
    System.err.flush();
    System.exit(code);
  }

  /** Runs one command line; relative paths resolve against cwd. Returns the exit status. */
  public static int run(String[] argv, Path cwd, InputStream stdin, ByteArrayOutputStream out,
                        ByteArrayOutputStream err) {
    PrintStream errp = new PrintStream(err, true, StandardCharsets.UTF_8);
    List<Object> policies = new ArrayList<>();  // String names and Path policy files, in order
    boolean report = false;
    String file = null;
    try {
      for (int i = 0; i < argv.length; i++) {
        String a = argv[i];
        switch (a) {
          case "-p": case "--policy":
            policies.add(value(argv, i++, a));
            break;
          case "-f": case "--policy-file":
            policies.add(cwd.resolve(value(argv, i++, a)));
            break;
          case "--report":
            report = true;
            break;
          default:
            if (a.length() > 1 && a.charAt(0) == '-') {
              throw new UsageError("unknown flag " + a);
            }
            if (file != null) {
              throw new UsageError("expected at most one FILE argument");
            }
            file = a;
        }
      }
      if (policies.isEmpty()) {
        throw new UsageError("no policy given");
      }
      byte[] input;
      try {
        input = file == null ? stdin.readAllBytes() : Files.readAllBytes(cwd.resolve(file));
      } catch (IOException e) {
        throw new UsageError("cannot read " + (file == null ? "standard input" : file));
      }
      PolicyFactory factory = null;
      for (Object p : policies) {
        PolicyFactory next = p instanceof String ? named((String) p) : fromFile((Path) p);
        factory = factory == null ? next : factory.and(next);
      }
      String html = new String(input, StandardCharsets.UTF_8);
      HtmlChangeListener<Object> listener = report ? new Reporter(errp) : null;
      String sanitized = factory.sanitize(html, listener, null);
      out.writeBytes(sanitized.getBytes(StandardCharsets.UTF_8));
      return 0;
    } catch (UsageError e) {
      err.reset();
      errp.print("html-sanitize: " + e.getMessage() + "\n");
      return 2;
    } catch (PolicyError e) {
      err.reset();
      errp.print("html-sanitize: " + e.getMessage() + "\n");
      return 1;
    }
  }

  private static String value(String[] argv, int i, String flag) throws UsageError {
    if (i + 1 >= argv.length) {
      throw new UsageError("flag " + flag + " needs a value");
    }
    return argv[i + 1];
  }

  private static PolicyFactory named(String name) throws UsageError {
    switch (name) {
      case "formatting": return Sanitizers.FORMATTING;
      case "blocks": return Sanitizers.BLOCKS;
      case "styles": return Sanitizers.STYLES;
      case "links": return Sanitizers.LINKS;
      case "tables": return Sanitizers.TABLES;
      case "images": return Sanitizers.IMAGES;
      case "ebay": return EbayPolicyExample.POLICY_DEFINITION;
      case "slashdot": return (PolicyFactory) SlashdotPolicyExample.POLICY_DEFINITION;
      case "urltext": return urlText();
      default: throw new UsageError("unknown policy " + name);
    }
  }

  /** The policy UrlTextExample.run builds, with its package-private AppendDomainAfterText postprocessor. */
  private static PolicyFactory urlText() {
    final Constructor<?> wrapper;
    try {
      wrapper = Class.forName("org.owasp.html.examples.UrlTextExample$AppendDomainAfterText")
          .getDeclaredConstructor(HtmlStreamEventReceiver.class);
      wrapper.setAccessible(true);
    } catch (ReflectiveOperationException e) {
      throw new IllegalStateException(e);
    }
    return new HtmlPolicyBuilder()
      .allowAttributes("src").onElements("img")
      .allowAttributes("href").onElements("a")
      .allowStandardUrlProtocols()
      .allowElements(
          "a", "label", "h1", "h2", "h3", "h4", "h5", "h6",
          "p", "i", "b", "u", "strong", "em", "small", "big", "pre", "code",
          "cite", "samp", "sub", "sup", "strike", "center", "blockquote",
          "hr", "br", "col", "font", "span", "div", "img",
          "ul", "ol", "li", "dd", "dt", "dl", "tbody", "thead", "tfoot",
          "table", "td", "th", "tr", "colgroup", "fieldset", "legend"
      )
      .withPostprocessor(sink -> {
        try {
          return (HtmlStreamEventReceiver) wrapper.newInstance(sink);
        } catch (ReflectiveOperationException e) {
          throw new IllegalStateException(e);
        }
      }).toFactory();
  }

  // ---------------------------------------------------------------- policy files

  private static PolicyFactory fromFile(Path path) throws UsageError, PolicyError {
    String text;
    try {
      text = new String(Files.readAllBytes(path), StandardCharsets.UTF_8);
    } catch (IOException e) {
      throw new UsageError("cannot read " + path.getFileName());
    }
    Object json;
    try {
      json = new Json(text).document();
    } catch (IllegalArgumentException e) {
      throw new UsageError("policy file is not valid JSON");
    }
    if (!(json instanceof List)) {
      throw new UsageError("policy file must be a JSON array of steps");
    }
    HtmlPolicyBuilder b = new HtmlPolicyBuilder();
    try {
      for (Object step : (List<?>) json) {
        applyStep(b, step);
      }
      return b.toFactory();
    } catch (RuntimeException e) {
      throw new PolicyError(String.valueOf(e.getMessage()));
    }
  }

  private static final Set<String> METHODS = Set.of(
      "allowElements", "disallowElements", "allowCommonInlineFormattingElements", "allowCommonBlockElements",
      "allowTextIn", "disallowTextIn", "allowWithoutAttributes", "disallowWithoutAttributes", "allowAttributes",
      "disallowAttributes", "requireRelNofollowOnLinks", "requireRelsOnLinks", "skipRelsOnLinks",
      "allowUrlProtocols", "disallowUrlProtocols", "allowStandardUrlProtocols", "allowOnlyRelativeUrls",
      "allowStyling", "allowUrlsInStyles");

  private static void applyStep(HtmlPolicyBuilder b, Object step) throws UsageError, PolicyError {
    if (!(step instanceof Map)) {
      throw new UsageError("a policy step must be a JSON object");
    }
    Map<?, ?> m = (Map<?, ?>) step;
    String method = null;
    for (Object k : m.keySet()) {
      if (METHODS.contains(k)) {
        if (method != null) {
          throw new UsageError("a policy step names more than one builder method");
        }
        method = (String) k;
      }
    }
    if (method == null) {
      throw new UsageError("a policy step names no builder method");
    }
    Set<String> extra = new LinkedHashSet<>();
    for (Object k : m.keySet()) {
      if (!k.equals(method)) {
        extra.add((String) k);
      }
    }
    Object arg = m.get(method);
    switch (method) {
      case "allowElements":
        allowExtra(extra, "renameTo");
        if (m.containsKey("renameTo")) {
          final String to = string(m.get("renameTo"));
          b.allowElements((ElementPolicy) (elementName, attrs) -> to, strings(arg));
        } else {
          b.allowElements(strings(arg));
        }
        return;
      case "allowAttributes":
      case "disallowAttributes": {
        allowExtra(extra, "matching", "globally", "onElements");
        HtmlPolicyBuilder.AttributeBuilder ab = method.equals("allowAttributes")
            ? b.allowAttributes(strings(arg)) : b.disallowAttributes(strings(arg));
        if (m.containsKey("matching")) {
          for (Object matcher : list(m.get("matching"))) {
            if (matcher instanceof Map) {
              Map<?, ?> mm = (Map<?, ?>) matcher;
              for (Object k : mm.keySet()) {
                if (!k.equals("values") && !k.equals("ignoreCase")) {
                  throw new UsageError("unknown matcher key " + k);
                }
              }
              boolean ignoreCase = mm.containsKey("ignoreCase") && bool(mm.get("ignoreCase"));
              ab.matching(ignoreCase, strings(mm.get("values")));
            } else {
              ab.matching(attributePolicy(matcher));
            }
          }
        }
        boolean globally = m.containsKey("globally");
        if (globally == m.containsKey("onElements")) {
          throw new UsageError("an attribute step needs exactly one of globally and onElements");
        }
        if (globally) {
          if (!bool(m.get("globally"))) {
            throw new UsageError("globally must be true");
          }
          ab.globally();
        } else {
          ab.onElements(strings(m.get("onElements")));
        }
        return;
      }
      case "allowStyling":
        allowExtra(extra);
        if (Boolean.TRUE.equals(arg)) {
          b.allowStyling();
        } else {
          b.allowStyling(schema(arg));
        }
        return;
      case "allowUrlsInStyles":
        allowExtra(extra);
        b.allowUrlsInStyles(attributePolicy(arg));
        return;
      default:
        break;
    }
    allowExtra(extra);
    switch (method) {
      case "disallowElements": b.disallowElements(strings(arg)); break;
      case "allowCommonInlineFormattingElements": flag(arg); b.allowCommonInlineFormattingElements(); break;
      case "allowCommonBlockElements": flag(arg); b.allowCommonBlockElements(); break;
      case "allowTextIn": b.allowTextIn(strings(arg)); break;
      case "disallowTextIn": b.disallowTextIn(strings(arg)); break;
      case "allowWithoutAttributes": b.allowWithoutAttributes(strings(arg)); break;
      case "disallowWithoutAttributes": b.disallowWithoutAttributes(strings(arg)); break;
      case "requireRelNofollowOnLinks": flag(arg); b.requireRelNofollowOnLinks(); break;
      case "requireRelsOnLinks": b.requireRelsOnLinks(strings(arg)); break;
      case "skipRelsOnLinks": b.skipRelsOnLinks(strings(arg)); break;
      case "allowUrlProtocols": b.allowUrlProtocols(strings(arg)); break;
      case "disallowUrlProtocols": b.disallowUrlProtocols(strings(arg)); break;
      case "allowStandardUrlProtocols": flag(arg); b.allowStandardUrlProtocols(); break;
      case "allowOnlyRelativeUrls": flag(arg); b.allowOnlyRelativeUrls(); break;
      default: throw new UsageError("unknown builder method " + method);
    }
  }

  private static void allowExtra(Set<String> extra, String... allowed) throws UsageError {
    for (String k : extra) {
      if (!List.of(allowed).contains(k)) {
        throw new UsageError("unexpected key " + k);
      }
    }
  }

  private static AttributePolicy attributePolicy(Object o) throws UsageError {
    if ("identity".equals(o)) {
      return AttributePolicy.IDENTITY_ATTRIBUTE_POLICY;
    }
    if ("reject".equals(o)) {
      return AttributePolicy.REJECT_ALL_ATTRIBUTE_POLICY;
    }
    throw new UsageError("unknown attribute policy");
  }

  private static CssSchema schema(Object o) throws UsageError, PolicyError {
    if ("default".equals(o)) {
      return CssSchema.DEFAULT;
    }
    if (!(o instanceof Map) || ((Map<?, ?>) o).isEmpty()) {
      throw new UsageError("a schema must be \"default\" or a JSON object");
    }
    Map<?, ?> m = (Map<?, ?>) o;
    if (m.containsKey("base") || m.containsKey("overrides")) {
      if (m.size() != 2 || !m.containsKey("base") || !m.containsKey("overrides")) {
        throw new UsageError("an override schema needs exactly base and overrides");
      }
      CssSchema base = schema(m.get("base"));
      return base.withOverrides(properties(m.get("overrides")));
    }
    if (m.size() != 1) {
      throw new UsageError("a schema object has exactly one key");
    }
    String k = (String) m.keySet().iterator().next();
    Object v = m.get(k);
    switch (k) {
      case "properties": return CssSchema.withProperties(List.of(strings(v)));
      case "define": return CssSchema.withProperties(properties(v));
      case "union": return CssSchema.union(schemas(v));
      case "intersection": return CssSchema.intersection(schemas(v));
      default: throw new UsageError("unknown schema key " + k);
    }
  }

  private static CssSchema[] schemas(Object o) throws UsageError, PolicyError {
    List<?> l = list(o);
    CssSchema[] out = new CssSchema[l.size()];
    for (int i = 0; i < out.length; i++) {
      out[i] = schema(l.get(i));
    }
    return out;
  }

  private static Map<String, CssSchema.Property> properties(Object o) throws UsageError, PolicyError {
    Map<String, CssSchema.Property> out = new LinkedHashMap<>();
    for (Map.Entry<?, ?> e : object(o).entrySet()) {
      out.put((String) e.getKey(), property(e.getValue()));
    }
    return out;
  }

  private static CssSchema.Property property(Object o) throws UsageError, PolicyError {
    Map<?, ?> m = object(o);
    if (m.containsKey("like")) {
      for (Object k : m.keySet()) {
        if (!List.of("like", "withLiterals", "withoutLiterals", "withFunctions").contains(k)) {
          throw new UsageError("unknown property key " + k);
        }
      }
      String name = string(m.get("like"));
      CssSchema.Property p = CssSchema.DEFAULT.property(name);
      if (p == null) {
        throw new PolicyError("unknown property " + name);
      }
      if (m.containsKey("withLiterals")) {
        p = p.withLiterals(strings(m.get("withLiterals")));
      }
      if (m.containsKey("withoutLiterals")) {
        p = p.withoutLiterals(strings(m.get("withoutLiterals")));
      }
      if (m.containsKey("withFunctions")) {
        p = p.withFunctions(stringMap(m.get("withFunctions")));
      }
      return p;
    }
    for (Object k : m.keySet()) {
      if (!List.of("bits", "literals", "functions").contains(k)) {
        throw new UsageError("unknown property key " + k);
      }
    }
    Object bits = m.get("bits");
    if (!(bits instanceof Long)) {
      throw new UsageError("bits must be an integer");
    }
    Set<String> literals = new LinkedHashSet<>(List.of(m.containsKey("literals")
        ? strings(m.get("literals")) : new String[0]));
    Map<String, String> fns = m.containsKey("functions") ? stringMap(m.get("functions")) : new LinkedHashMap<>();
    return new CssSchema.Property((int) (long) (Long) bits, literals, fns);
  }

  private static Map<?, ?> object(Object o) throws UsageError {
    if (!(o instanceof Map)) {
      throw new UsageError("expected a JSON object");
    }
    return (Map<?, ?>) o;
  }

  private static List<?> list(Object o) throws UsageError {
    if (!(o instanceof List)) {
      throw new UsageError("expected a JSON array");
    }
    return (List<?>) o;
  }

  private static String string(Object o) throws UsageError {
    if (!(o instanceof String)) {
      throw new UsageError("expected a JSON string");
    }
    return (String) o;
  }

  private static boolean bool(Object o) throws UsageError {
    if (!(o instanceof Boolean)) {
      throw new UsageError("expected true or false");
    }
    return (Boolean) o;
  }

  private static void flag(Object o) throws UsageError {
    if (!Boolean.TRUE.equals(o)) {
      throw new UsageError("this step takes true");
    }
  }

  private static String[] strings(Object o) throws UsageError {
    List<?> l = list(o);
    String[] out = new String[l.size()];
    for (int i = 0; i < out.length; i++) {
      out[i] = string(l.get(i));
    }
    return out;
  }

  private static Map<String, String> stringMap(Object o) throws UsageError {
    Map<String, String> out = new LinkedHashMap<>();
    for (Map.Entry<?, ?> e : object(o).entrySet()) {
      out.put((String) e.getKey(), string(e.getValue()));
    }
    return out;
  }

  // ---------------------------------------------------------------- --report

  static final class Reporter implements HtmlChangeListener<Object> {
    private final PrintStream err;

    Reporter(PrintStream err) { this.err = err; }

    private void line(String... parts) {
      StringBuilder sb = new StringBuilder("[");
      for (int i = 0; i < parts.length; i++) {
        if (i > 0) {
          sb.append(',');
        }
        sb.append('"');
        String s = parts[i];
        for (int j = 0; j < s.length(); j++) {
          char c = s.charAt(j);
          if (c == '"' || c == '\\') {
            sb.append('\\').append(c);
          } else if (c >= 0x20 && c <= 0x7e) {
            sb.append(c);
          } else {
            sb.append(String.format("\\u%04x", (int) c));
          }
        }
        sb.append('"');
      }
      err.print(sb.append("]\n"));
    }

    @Override public void discardedTag(Object context, String elementName) {
      line("discardedTag", elementName);
    }

    @Override public void discardedAttributes(Object context, String tagName, String... attributeNames) {
      String[] parts = new String[attributeNames.length + 2];
      parts[0] = "discardedAttributes";
      parts[1] = tagName;
      System.arraycopy(attributeNames, 0, parts, 2, attributeNames.length);
      line(parts);
    }

    @Override public void discardedAttribute(Object context, String tagName, String attributeName,
                                             String attributeValue) {
      line("discardedAttribute", tagName, attributeName, attributeValue);
    }

    @Override public void discardedText(Object context, String elementName, String text) {
      line("discardedText", elementName, text);
    }
  }

  // ---------------------------------------------------------------- JSON

  /** A strict JSON reader: objects keep their key order (a repeated key keeps the last value), numbers are
   *  integers (Long). */
  static final class Json {
    private final String s;
    private int i;

    Json(String s) { this.s = s; }

    Object document() {
      Object v = value();
      ws();
      if (i != s.length()) {
        throw new IllegalArgumentException("trailing text");
      }
      return v;
    }

    private void ws() {
      while (i < s.length() && " \t\n\r".indexOf(s.charAt(i)) >= 0) {
        i++;
      }
    }

    private Object value() {
      ws();
      if (i >= s.length()) {
        throw new IllegalArgumentException("end of input");
      }
      char c = s.charAt(i);
      switch (c) {
        case '{': {
          i++;
          Map<String, Object> m = new LinkedHashMap<>();
          ws();
          if (peek('}')) {
            return m;
          }
          do {
            ws();
            if (i >= s.length() || s.charAt(i) != '"') {
              throw new IllegalArgumentException("key");
            }
            String k = str();
            ws();
            expect(':');
            m.put(k, value());
            ws();
          } while (peek(','));
          expect('}');
          return m;
        }
        case '[': {
          i++;
          List<Object> l = new ArrayList<>();
          ws();
          if (peek(']')) {
            return l;
          }
          do {
            l.add(value());
            ws();
          } while (peek(','));
          expect(']');
          return l;
        }
        case '"':
          return str();
        default:
          if (s.startsWith("true", i)) { i += 4; return Boolean.TRUE; }
          if (s.startsWith("false", i)) { i += 5; return Boolean.FALSE; }
          if (s.startsWith("null", i)) { i += 4; return null; }
          int start = i;
          if (peek('-')) { /* sign */ }
          while (i < s.length() && Character.isDigit(s.charAt(i)) && s.charAt(i) < 0x80) {
            i++;
          }
          String num = s.substring(start, i);
          if (num.isEmpty() || num.equals("-")
              || (num.length() > 1 && num.charAt(num.charAt(0) == '-' ? 1 : 0) == '0')) {
            throw new IllegalArgumentException("number");
          }
          return Long.parseLong(num);
      }
    }

    private boolean peek(char c) {
      if (i < s.length() && s.charAt(i) == c) {
        i++;
        return true;
      }
      return false;
    }

    private void expect(char c) {
      if (!peek(c)) {
        throw new IllegalArgumentException("expected " + c);
      }
    }

    private String str() {
      expect('"');
      StringBuilder sb = new StringBuilder();
      while (true) {
        if (i >= s.length()) {
          throw new IllegalArgumentException("unterminated string");
        }
        char c = s.charAt(i++);
        if (c == '"') {
          return sb.toString();
        }
        if (c < 0x20) {
          throw new IllegalArgumentException("control character");
        }
        if (c != '\\') {
          sb.append(c);
          continue;
        }
        if (i >= s.length()) {
          throw new IllegalArgumentException("escape");
        }
        char e = s.charAt(i++);
        switch (e) {
          case '"': case '\\': case '/': sb.append(e); break;
          case 'b': sb.append('\b'); break;
          case 'f': sb.append('\f'); break;
          case 'n': sb.append('\n'); break;
          case 'r': sb.append('\r'); break;
          case 't': sb.append('\t'); break;
          case 'u':
            if (i + 4 > s.length()) {
              throw new IllegalArgumentException("escape");
            }
            sb.append((char) Integer.parseInt(s.substring(i, i + 4), 16));
            i += 4;
            break;
          default:
            throw new IllegalArgumentException("escape");
        }
      }
    }
  }
}
JAVA
COPY <<'EOF' /opt/reference/html-sanitize
#!/bin/sh
exec /opt/java/openjdk/bin/java -cp /opt/original/owasp-java-html-sanitizer/target/owasp-java-html-sanitizer-20261011.1.jar:/opt/original/examples/target/examples-20261011.1.jar:/opt/reference/classes HtmlSanitizeCli "$@"
EOF
RUN javac --release 17 -Xlint:-options \
      -cp owasp-java-html-sanitizer/target/owasp-java-html-sanitizer-20261011.1.jar:examples/target/examples-20261011.1.jar \
      -d /opt/reference/classes /opt/reference/HtmlSanitizeCli.java

FROM --platform=$BUILDPLATFORM golang:1.23.12-bookworm@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS toolchain
ARG TARGETOS
ARG TARGETARCH
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
WORKDIR /fetch
RUN case "${TARGETARCH}" in \
      amd64) GO_SHA256=d3847fef834e9db11bf64e3fb34db9c04db14e068eeb064f49af747010454f90 ;; \
      arm64) GO_SHA256=52ce172f96e21da53b1ae9079808560d49b02ac86cecfa457217597f9bc28ab3 ;; \
      *) echo "unsupported TARGETARCH ${TARGETARCH}" >&2; exit 1 ;; \
    esac \
 && curl -fsSL --retry 5 --retry-all-errors -o go.tar.gz "https://dl.google.com/go/go1.23.12.${TARGETOS}-${TARGETARCH}.tar.gz" \
 && printf '%s  %s\n' "${GO_SHA256}" go.tar.gz | sha256sum -c - \
 && mkdir -p /out/usr/local \
 && tar -C /out/usr/local -xzf go.tar.gz \
 && rm go.tar.gz

FROM debian:bookworm-slim@sha256:7c7b2c966bc9ee8cedfeef67e0e279108992c77681fa595db4a9d65c06ccc587 AS runtime
ARG BASE_SHA
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
LABEL org.opencontainers.image.source="https://github.com/OWASP/java-html-sanitizer" \
      org.opencontainers.image.revision="${BASE_SHA}" \
      org.opencontainers.image.licenses="Apache-2.0 OR BSD-2-Clause"
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20260919T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20260919T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 \
      python3 curl ca-certificates bash procps tmux \
 && find /var/lib/apt/lists -mindepth 1 -delete \
 && git --version && python3 --version
COPY --from=toolchain /out/usr/local/go /usr/local/go
COPY --from=reference /opt/java/openjdk /opt/java/openjdk
COPY --from=reference /ref/ /opt/original/
COPY --from=reference /opt/reference/ /opt/reference/
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && chmod 755 /opt/reference/html-sanitize \
 && chown -R root:root /opt/java /opt/original /opt/reference \
 && chmod -R a+rX,a-w /opt/java /opt/original /opt/reference \
 && test "$(printf '<b>x</b><script>y</script>' | /opt/reference/html-sanitize -p formatting)" = "<b>x</b>" \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
COPY --from=fetch --chown=1000:1000 /out/workspace/ /workspace/
ENV PATH=/usr/local/go/bin:/home/agent/go/bin:/opt/java/openjdk/bin:/opt/reference:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    JAVA_HOME=/opt/java/openjdk \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    CGO_ENABLED=0
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "5bd41a32f6f8a85ea9329335e8182727f17e7d56" \
 && test -z "$(git -C /workspace status --porcelain)" \
 && setpriv --reuid 1000 --regid 1000 --clear-groups env HOME=/home/agent sh -c \
      'cd /home/agent && printf "<i>x</i>" | html-sanitize -p formatting > /dev/null && go version > /dev/null && java -version 2> /dev/null && python3 --version > /dev/null' \
 && find /tmp /var/tmp -mindepth 1 -delete \
 && find /home/agent -mindepth 1 -maxdepth 1 -name .cache -exec rm -r {} + \
 && test -z "$(find /tmp /var/tmp -mindepth 1 -print -quit)"
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
