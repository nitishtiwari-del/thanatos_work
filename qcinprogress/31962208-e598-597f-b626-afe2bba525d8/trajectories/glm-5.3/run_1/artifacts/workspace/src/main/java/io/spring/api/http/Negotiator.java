package io.spring.api.http;

import java.nio.charset.Charset;
import java.nio.charset.IllegalCharsetNameException;
import java.nio.charset.UnsupportedCharsetException;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Content negotiation over the Accept header, with the semantics of the original's media types: the
 * parsing of the header, the compatibility of an accepted type with a producible one, which type it
 * picked to write the answer with, and the charsets its JSON converter could write.
 */
final class Negotiator {

  private Negotiator() {}

  /** The media type the original's JSON converter produced besides the suffixed family. */
  static final Negotiator.MediaType APPLICATION_JSON =
      new Negotiator.MediaType("application", "json", new LinkedHashMap<>());

  /** The suffixed JSON family it produced, which a suffixed request could name instead. */
  static final Negotiator.MediaType APPLICATION_ANY_JSON =
      new Negotiator.MediaType("application", "*+json", new LinkedHashMap<>());

  static final List<Negotiator.MediaType> PRODUCIBLE_JSON =
      List.of(APPLICATION_JSON, APPLICATION_ANY_JSON);

  /** The charsets the original's JSON converter could write, by the charset's canonical name. */
  private static final List<String> WRITABLE_CHARSETS =
      List.of("UTF-8", "US-ASCII", "UTF-16BE", "UTF-16LE", "UTF-32BE", "UTF-32LE");

  /** One media type of an Accept header, parsed the way the original parsed it. */
  static final class MediaType {

    final String type;
    final String subtype;
    /** The parameters in the order they were written, their keys compared without case. */
    final Map<String, String> parameters;

    final double quality;

    MediaType(String type, String subtype, Map<String, String> parameters, double quality) {
      this.type = type;
      this.subtype = subtype;
      this.parameters = parameters;
      this.quality = quality;
    }

    MediaType(String type, String subtype, Map<String, String> parameters) {
      this(type, subtype, parameters, 1.0);
    }

    boolean isWildcardType() {
      return "*".equals(type);
    }

    /** True for a plain wildcard subtype and for one behind a suffix, as "*" and "*+json". */
    boolean isWildcardSubtype() {
      return "*".equals(subtypeWithoutSuffix());
    }

    private String subtypeWithoutSuffix() {
      int suffixIndex = subtype.lastIndexOf('+');
      return suffixIndex > -1 ? subtype.substring(0, suffixIndex) : subtype;
    }

    /** The part behind the subtype's suffix, as the "json" of "vnd.api+json". */
    private String subtypeSuffix() {
      int suffixIndex = subtype.lastIndexOf('+');
      return suffixIndex > -1 ? subtype.substring(suffixIndex + 1) : null;
    }

    boolean isConcrete() {
      return !isWildcardType() && !isWildcardSubtype();
    }

    /** The plain wildcard type, which the original treated as no restriction at all. */
    boolean isAll() {
      return isWildcardType() && "*".equals(subtype) && parameters.isEmpty();
    }

    /** The charset parameter, resolved the way the original resolved it, or null when absent. */
    Charset charset() {
      String value = parameter("charset");
      return value == null ? null : Charset.forName(unquote(value));
    }

    String parameter(String name) {
      for (Map.Entry<String, String> entry : parameters.entrySet()) {
        if (entry.getKey().equalsIgnoreCase(name)) {
          return entry.getValue();
        }
      }
      return null;
    }

    /** The compatibility the original checked between an accepted and a producible type. */
    boolean isCompatibleWith(MediaType other) {
      if (other == null) {
        return false;
      }
      if (isWildcardType() || other.isWildcardType()) {
        return true;
      }
      if (!type.equals(other.type)) {
        return false;
      }
      if (subtype.equals(other.subtype)) {
        return true;
      }
      if ("*".equals(subtype) || "*".equals(other.subtype)) {
        return true;
      }
      if (isWildcardSubtype() || other.isWildcardSubtype()) {
        String thisSuffix = subtypeSuffix();
        String otherSuffix = other.subtypeSuffix();
        if (thisSuffix == null && otherSuffix == null) {
          return true;
        }
        if (thisSuffix == null) {
          return otherSuffix.equals(subtype);
        }
        if (otherSuffix == null) {
          return thisSuffix.equals(other.subtype);
        }
        return thisSuffix.equals(otherSuffix);
      }
      return false;
    }

    /** The producible type carrying the accepted quality, the way the original copied it across. */
    MediaType copyQualityValue(MediaType accepted) {
      String quality = accepted.parameter("q");
      if (quality == null) {
        return this;
      }
      Map<String, String> parameters = new LinkedHashMap<>(this.parameters);
      parameters.put("q", quality);
      return new MediaType(type, subtype, parameters, accepted.quality);
    }

    /**
     * The type without its quality factor, which the original dropped before it wrote the answer.
     */
    MediaType removeQualityValue() {
      if (parameter("q") == null) {
        return this;
      }
      Map<String, String> without = new LinkedHashMap<>();
      for (Map.Entry<String, String> entry : parameters.entrySet()) {
        if (!entry.getKey().equalsIgnoreCase("q")) {
          without.put(entry.getKey(), entry.getValue());
        }
      }
      return new MediaType(type, subtype, without, quality);
    }

    /** The type the original wrote into the answer's Content-Type. */
    @Override
    public String toString() {
      StringBuilder value = new StringBuilder(type).append('/').append(subtype);
      for (Map.Entry<String, String> entry : parameters.entrySet()) {
        value.append(';').append(entry.getKey()).append('=');
        if (entry.getKey().equalsIgnoreCase("charset")) {
          value.append(unquote(entry.getValue()));
        } else {
          value.append(entry.getValue());
        }
      }
      return value.toString();
    }

    /** The order the original sorted the types it could use by: the more specific one first. */
    int compareSpecificity(MediaType other) {
      if (isWildcardType() && !other.isWildcardType()) {
        return 1;
      }
      if (other.isWildcardType() && !isWildcardType()) {
        return -1;
      }
      if (!type.equals(other.type)) {
        return 0;
      }
      if (isWildcardSubtype() && !other.isWildcardSubtype()) {
        return 1;
      }
      if (other.isWildcardSubtype() && !isWildcardSubtype()) {
        return -1;
      }
      if (!subtype.equals(other.subtype)) {
        return 0;
      }
      return Integer.compare(other.parameters.size(), parameters.size());
    }

    /** The higher quality first, the tie-break of that order. */
    int compareQuality(MediaType other) {
      return Double.compare(other.quality, quality);
    }

    private String unquote(String value) {
      if (value.length() > 1 && value.startsWith("\"") && value.endsWith("\"")) {
        return value.substring(1, value.length() - 1);
      }
      return value;
    }
  }

  /** The failure of parsing an Accept header, which the original answered with no content. */
  static final class ParseException extends Exception {}

  /**
   * Parses an Accept header the way the original did: comma separated entries, the empty ones
   * ignored, and one entry its parser could not read failing the whole header.
   */
  static List<MediaType> parseAccept(String header) throws ParseException {
    List<MediaType> mediaTypes = new ArrayList<>();
    if (header == null) {
      return mediaTypes;
    }
    for (String entry : header.split(",")) {
      if (entry.trim().isEmpty()) {
        continue;
      }
      mediaTypes.add(parse(entry));
    }
    return mediaTypes;
  }

  /** Parses one media type entry, refusing what the original's parser refused. */
  static MediaType parse(String entry) throws ParseException {
    String[] parts = entry.split(";");
    String fullType = parts[0].trim();
    int slash = fullType.indexOf('/');
    if (slash < 0) {
      throw new ParseException();
    }
    String type = fullType.substring(0, slash).trim();
    String subtype = fullType.substring(slash + 1).trim();
    if (!isToken(type) || !isToken(subtype)) {
      throw new ParseException();
    }
    Map<String, String> parameters = new LinkedHashMap<>();
    for (int i = 1; i < parts.length; i++) {
      String parameter = parts[i];
      int equals = parameter.indexOf('=');
      if (equals < 0) {
        continue;
      }
      String name = parameter.substring(0, equals).trim();
      String value = parameter.substring(equals + 1).trim();
      if (name.isEmpty() || value.isEmpty() || !isToken(name)) {
        throw new ParseException();
      }
      if (!isQuotedString(value) && !isToken(value)) {
        throw new ParseException();
      }
      parameters.put(name.toLowerCase(Locale.ROOT), value);
    }
    String qualityValue = parameters.get("q");
    if (qualityValue != null) {
      try {
        Double.parseDouble(unquote(qualityValue));
      } catch (NumberFormatException e) {
        throw new ParseException();
      }
    }
    String charsetValue = parameters.get("charset");
    if (charsetValue != null) {
      try {
        Charset.forName(unquote(charsetValue));
      } catch (IllegalCharsetNameException | UnsupportedCharsetException e) {
        throw new ParseException();
      }
    }
    return new MediaType(
        type.toLowerCase(Locale.ROOT),
        subtype.toLowerCase(Locale.ROOT),
        parameters,
        qualityValue == null ? 1.0 : Double.parseDouble(unquote(qualityValue)));
  }

  /**
   * The type the original's JSON converter wrote its answer with: the accepted type it could
   * satisfy best, or null for the converter's own default. Throws when nothing it produced was
   * acceptable, which it answered with no content at all.
   */
  static MediaType selectJson(List<MediaType> accepted) throws ParseException {
    if (accepted.isEmpty() || anyIsAll(accepted)) {
      return null;
    }
    List<MediaType> usable = new ArrayList<>();
    for (MediaType acceptedType : accepted) {
      for (MediaType producible : PRODUCIBLE_JSON) {
        if (acceptedType.isCompatibleWith(producible)) {
          MediaType producibleToUse = producible.copyQualityValue(acceptedType);
          usable.add(
              acceptedType.compareSpecificity(producibleToUse) <= 0
                  ? acceptedType
                  : producibleToUse);
        }
      }
    }
    if (usable.isEmpty()) {
      throw new ParseException();
    }
    usable.sort(
        (first, second) ->
            first.compareSpecificity(second) != 0
                ? first.compareSpecificity(second)
                : first.compareQuality(second));
    for (MediaType mediaType : usable) {
      if (mediaType.isConcrete()) {
        return mediaType.removeQualityValue();
      }
    }
    return null;
  }

  /** True when the original's JSON converter could write in the selected type's charset. */
  static boolean writableJson(MediaType selected) {
    if (selected == null) {
      return true;
    }
    Charset charset = selected.charset();
    return charset == null || WRITABLE_CHARSETS.contains(charset.name());
  }

  private static boolean anyIsAll(List<MediaType> accepted) {
    for (MediaType mediaType : accepted) {
      if (mediaType.isAll()) {
        return true;
      }
    }
    return false;
  }

  private static String unquote(String value) {
    if (value.length() > 1 && value.startsWith("\"") && value.endsWith("\"")) {
      return value.substring(1, value.length() - 1);
    }
    return value;
  }

  private static boolean isQuotedString(String value) {
    return value.length() > 1 && value.startsWith("\"") && value.endsWith("\"");
  }

  private static boolean isToken(String value) {
    if (value.isEmpty()) {
      return false;
    }
    for (int i = 0; i < value.length(); i++) {
      char c = value.charAt(i);
      if (!Character.isLetterOrDigit(c) && "!#$%&'*+-.^_`|~".indexOf(c) < 0) {
        return false;
      }
    }
    return true;
  }
}
