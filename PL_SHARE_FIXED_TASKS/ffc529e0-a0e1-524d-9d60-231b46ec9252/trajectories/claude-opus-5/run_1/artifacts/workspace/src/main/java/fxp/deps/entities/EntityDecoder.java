/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the @nodable/entities package (https://www.npmjs.com/package/@nodable/entities), a
 * runtime dependency of fast-xml-parser.
 */
package fxp.deps.entities;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSNull;
import fxp.js.JSNumber;
import fxp.js.JSObject;
import fxp.js.JSString;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * Replaces the entity references of a string in a single pass, as the @nodable/entities package
 * does.
 *
 * <p>Lookup goes from the entities of the current document (the DOCTYPE ones), through the
 * persistent external entities, to the base map of the XML entities and whatever named entities
 * the caller added. Numeric references are resolved from their code point, under the controls the
 * {@code ncr} option sets.</p>
 */
public final class EntityDecoder {

  /** What a registration hook may ask for. */
  public static final String ACTION_ALLOW = "allow";

  /** What a registration hook may ask for. */
  public static final String ACTION_BLOCK = "block";

  /** What a registration hook may ask for. */
  public static final String ACTION_THROW = "throw";

  private static final String TIER_EXTERNAL = "external";
  private static final String TIER_BASE = "base";
  private static final String TIER_ALL = "all";

  private static final Set<Character> SPECIAL_CHARS = specialChars();

  private static final Double LEVEL_ALLOW = 0.0;
  private static final Double LEVEL_LEAVE = 1.0;
  private static final Double LEVEL_REMOVE = 2.0;
  private static final Double LEVEL_THROW = 3.0;

  private final Object maxTotalExpansions;
  private final Object maxExpandedLength;
  private final JSFunction postCheck;
  private final List<Object> limitTiers;
  private final Object numericAllowed;
  private final Map<String, String> baseMap;
  private final Set<String> removeSet;
  private final Set<String> leaveSet;
  private final JSFunction onExternalEntity;
  private final JSFunction onInputEntity;
  private Map<String, String> externalMap = new LinkedHashMap<>();
  private Map<String, String> inputMap = new LinkedHashMap<>();
  private double xmlVersion;
  private Object onLevel;
  private Object nullLevel;
  private double totalExpansions;
  private double expandedLength;

  /**
   * Creates a decoder.
   *
   * @param options the options object, every member of which may hold any value
   */
  public EntityDecoder(Object options) {
    Object limit = JS.truthy(property(options, "limit")) ? property(options, "limit")
        : new JSObject();
    this.maxTotalExpansions = orZero(property(limit, "maxTotalExpansions"));
    this.maxExpandedLength = orZero(property(limit, "maxExpandedLength"));
    Object check = property(options, "postCheck");
    this.postCheck = check instanceof JSFunction function ? function : null;
    Object applyLimitsTo = property(limit, "applyLimitsTo");
    this.limitTiers = parseLimitTiers(applyLimitsTo == null ? TIER_EXTERNAL : applyLimitsTo);
    Object numeric = property(options, "numericAllowed");
    this.numericAllowed = numeric == null ? Boolean.TRUE : numeric;
    Object named = property(options, "namedEntities");
    this.baseMap = mergeEntityMaps(Entities.xml(), JS.truthy(named) ? named : null);
    this.removeSet = stringSet(property(options, "remove"));
    this.leaveSet = stringSet(property(options, "leave"));
    Object ncr = property(options, "ncr");
    if (!JS.truthy(ncr)) {
      this.xmlVersion = 1.0;
      this.onLevel = LEVEL_ALLOW;
      this.nullLevel = LEVEL_REMOVE;
    } else {
      this.xmlVersion = JS.strictEquals(property(ncr, "xmlVersion"), 1.1) ? 1.1 : 1.0;
      Object level = level(property(ncr, "onNCR"));
      this.onLevel = level == null ? LEVEL_ALLOW : level;
      Object nullSetting = level(property(ncr, "nullNCR"));
      this.nullLevel = JS.mathMax(nullSetting == null ? LEVEL_REMOVE : nullSetting, LEVEL_REMOVE);
    }
    Object external = property(options, "onExternalEntity");
    this.onExternalEntity = external instanceof JSFunction function ? function : null;
    Object input = property(options, "onInputEntity");
    this.onInputEntity = input instanceof JSFunction function ? function : null;
  }

  private static Set<Character> specialChars() {
    Set<Character> chars = new HashSet<>();
    for (char c : "!?\\\\/[]$%{}^&*()<>|+".toCharArray()) {
      chars.add(c);
    }
    return Set.copyOf(chars);
  }

  /** The severity levels of the numeric character reference controls. */
  private static Object level(Object name) {
    if (name == null) {
      return null;
    }
    JSObject levels = new JSObject();
    levels.put("allow", LEVEL_ALLOW);
    levels.put("leave", LEVEL_LEAVE);
    levels.put("remove", LEVEL_REMOVE);
    levels.put("throw", LEVEL_THROW);
    return levels.get(JS.toStr(name));
  }

  private static Object orZero(Object value) {
    return JS.truthy(value) ? value : 0.0;
  }

  private static Object property(Object target, String key) {
    if (target == null || target == JSNull.NULL) {
      return null;
    }
    return JS.getProperty(target, key);
  }

  /**
   * Resolves the {@code applyLimitsTo} option into the tiers the limits apply to.
   *
   * @param raw the option value
   * @return the tiers
   */
  private static List<Object> parseLimitTiers(Object raw) {
    if (!JS.truthy(raw) || JS.strictEquals(raw, TIER_EXTERNAL)) {
      return List.of(TIER_EXTERNAL);
    }
    if (JS.strictEquals(raw, TIER_ALL)) {
      return List.of(TIER_ALL);
    }
    if (JS.strictEquals(raw, TIER_BASE)) {
      return List.of(TIER_BASE);
    }
    if (raw instanceof JSArray array) {
      return List.copyOf(new ArrayList<>(array.items()));
    }
    return List.of(TIER_EXTERNAL);
  }

  private static Set<String> stringSet(Object value) {
    Set<String> names = new HashSet<>();
    if (JS.truthy(value) && value instanceof JSArray array) {
      for (Object item : array.items()) {
        if (item instanceof String text) {
          names.add(text);
        }
      }
    }
    return names;
  }

  /**
   * Flattens one or more entity maps into a map from name to replacement text.
   *
   * @param maps the maps, each of which may hold plain strings or legacy value objects
   * @return the merged map
   */
  private static Map<String, String> mergeEntityMaps(Object... maps) {
    Map<String, String> out = new LinkedHashMap<>();
    for (Object map : maps) {
      if (!JS.truthy(map)) {
        continue;
      }
      for (String key : JS.keys(map)) {
        Object raw = JS.getProperty(map, key);
        if (raw instanceof String text) {
          out.put(key, text);
        } else if (JS.truthy(raw) && JS.isObject(raw)) {
          Object value = JS.getProperty(raw, "val");
          if (value instanceof String text) {
            out.put(key, text);
          }
        }
      }
    }
    return out;
  }

  /**
   * Validates that an entity name holds no dangerous character.
   *
   * @param name the entity name
   * @throws JSError an {@code Error} when the name holds one
   */
  private static void validateEntityName(Object name) {
    String text = JS.toStr(name);
    if (JSString.charIs(text, 0, '#')) {
      throw JSError.error("[EntityReplacer] Invalid character '#' in entity name: \"" + text
          + "\"");
    }
    int index = 0;
    while (index < text.length()) {
      int codePoint = text.codePointAt(index);
      if (codePoint <= 0xffff && SPECIAL_CHARS.contains((char) codePoint)) {
        throw JSError.error("[EntityReplacer] Invalid character '"
            + new String(Character.toChars(codePoint)) + "' in entity name: \"" + text + "\"");
      }
      index += Character.charCount(codePoint);
    }
  }

  /**
   * Replaces the whole set of persistent external entities.
   *
   * @param map the entities, or {@code null} to clear them
   */
  public void setExternalEntities(Object map) {
    if (JS.truthy(map)) {
      for (String key : JS.keys(map)) {
        validateEntityName(key);
      }
    }
    Map<String, String> flat = mergeEntityMaps(map);
    if (onExternalEntity == null) {
      externalMap = flat;
      return;
    }
    Map<String, String> filtered = new LinkedHashMap<>();
    flat.forEach((name, value) -> {
      if (applyRegistrationHook(onExternalEntity, name, value, TIER_EXTERNAL)) {
        filtered.put(name, value);
      }
    });
    externalMap = filtered;
  }

  /**
   * Adds the entities the current document declares, resetting the per-document counters.
   *
   * @param map the entities
   */
  public void addInputEntities(Object map) {
    totalExpansions = 0;
    expandedLength = 0;
    Map<String, String> flat = mergeEntityMaps(map);
    if (onInputEntity == null) {
      inputMap = flat;
      return;
    }
    Map<String, String> filtered = new LinkedHashMap<>();
    flat.forEach((name, value) -> {
      if (applyRegistrationHook(onInputEntity, name, value, "input")) {
        filtered.put(name, value);
      }
    });
    inputMap = filtered;
  }

  private boolean applyRegistrationHook(JSFunction hook, String name, String value,
      String context) {
    Object action = hook.call(name, value);
    if (JS.strictEquals(action, ACTION_BLOCK)) {
      return false;
    }
    if (JS.strictEquals(action, ACTION_THROW)) {
      throw JSError.error("[EntityDecoder] Registration of " + context + " entity \"&" + name
          + ";\" was rejected by hook");
    }
    return true;
  }

  /** Wipes the entities of the current document and resets the counters. */
  public void reset() {
    inputMap = new LinkedHashMap<>();
    totalExpansions = 0;
    expandedLength = 0;
  }

  /**
   * Sets the XML version that governs which code points a numeric reference may name.
   *
   * @param version the version, 1.1 or anything else for 1.0
   */
  public void setXmlVersion(Object version) {
    this.xmlVersion = JS.strictEquals(version, 1.1) ? 1.1 : 1.0;
  }

  /**
   * Replaces every entity reference of a string.
   *
   * @param value the string, or any value, which is returned unchanged when it is not a string
   * @return the string with its entities replaced, after the {@code postCheck} hook has seen it
   */
  public Object decode(Object value) {
    if (!(value instanceof String text) || ((String) value).isEmpty()) {
      return value;
    }
    if (text.indexOf('&') < 0) {
      return text;
    }
    List<String> chunks = new ArrayList<>();
    int length = text.length();
    int last = 0;
    int i = 0;
    boolean limitExpansions = JS.greaterThan(maxTotalExpansions, 0.0);
    boolean limitLength = JS.greaterThan(maxExpandedLength, 0.0);
    boolean checkLimits = limitExpansions || limitLength;
    while (i < length) {
      if (text.charAt(i) != '&') {
        i++;
        continue;
      }
      int j = i + 1;
      while (j < length && text.charAt(j) != ';' && (j - i) <= 32) {
        j++;
      }
      if (j >= length || text.charAt(j) != ';') {
        i++;
        continue;
      }
      String token = text.substring(i + 1, j);
      if (token.isEmpty()) {
        i++;
        continue;
      }
      String replacement;
      String tier;
      if (removeSet.contains(token)) {
        replacement = "";
        tier = TIER_EXTERNAL;
      } else if (leaveSet.contains(token)) {
        i++;
        continue;
      } else if (token.charAt(0) == '#') {
        String resolved = resolveNumeric(token);
        if (resolved == null) {
          i++;
          continue;
        }
        replacement = resolved;
        tier = TIER_BASE;
      } else {
        if (inputMap.containsKey(token)) {
          replacement = inputMap.get(token);
          tier = TIER_EXTERNAL;
        } else if (externalMap.containsKey(token)) {
          replacement = externalMap.get(token);
          tier = TIER_EXTERNAL;
        } else if (baseMap.containsKey(token)) {
          replacement = baseMap.get(token);
          tier = TIER_BASE;
        } else {
          replacement = null;
          tier = null;
        }
      }
      if (replacement == null) {
        i++;
        continue;
      }
      if (i > last) {
        chunks.add(text.substring(last, i));
      }
      chunks.add(replacement);
      last = j + 1;
      i = last;
      if (checkLimits && tierCounts(tier)) {
        if (limitExpansions) {
          totalExpansions++;
          if (JS.greaterThan(totalExpansions, maxTotalExpansions)) {
            throw JSError.error("[EntityReplacer] Entity expansion count limit exceeded: "
                + JSNumber.toString(totalExpansions) + " > "
                + JS.toStr(maxTotalExpansions));
          }
        }
        if (limitLength) {
          int delta = replacement.length() - (token.length() + 2);
          if (delta > 0) {
            expandedLength += delta;
            if (JS.greaterThan(expandedLength, maxExpandedLength)) {
              throw JSError.error("[EntityReplacer] Expanded content length limit exceeded: "
                  + JSNumber.toString(expandedLength) + " > "
                  + JS.toStr(maxExpandedLength));
            }
          }
        }
      }
    }
    if (last < length) {
      chunks.add(text.substring(last));
    }
    String result = chunks.isEmpty() ? text : String.join("", chunks);
    return postCheck == null ? result : postCheck.call(result, text);
  }

  private boolean tierCounts(String tier) {
    for (Object allowed : limitTiers) {
      if (JS.strictEquals(allowed, TIER_ALL)) {
        return true;
      }
    }
    for (Object allowed : limitTiers) {
      if (JS.strictEquals(allowed, tier)) {
        return true;
      }
    }
    return false;
  }

  /**
   * The strictest action a code point calls for, or null when it carries no restriction.
   *
   * @param codePoint the code point
   * @return the minimum level, or null for no restriction
   */
  private Object classify(double codePoint) {
    if (codePoint == 0) {
      return nullLevel;
    }
    if (codePoint >= 0xd800 && codePoint <= 0xdfff) {
      return LEVEL_REMOVE;
    }
    if (xmlVersion == 1.0 && codePoint >= 0x01 && codePoint <= 0x1f
        && codePoint != 0x09 && codePoint != 0x0a && codePoint != 0x0d) {
      return LEVEL_REMOVE;
    }
    return null;
  }

  /**
   * Resolves a numeric character reference.
   *
   * @param token the reference without its ampersand and semicolon
   * @return the replacement text, the empty string to remove it, or null to leave it as it is
   */
  private String resolveNumeric(String token) {
    double codePoint;
    int second = JSString.charCodeAt(token, 1);
    if (second == 'x' || second == 'X') {
      codePoint = JSNumber.parseInt(JSString.substring(token, 2), 16);
    } else {
      codePoint = JSNumber.parseInt(JSString.substring(token, 1), 10);
    }
    if (Double.isNaN(codePoint) || codePoint < 0 || codePoint > 0x10ffff) {
      return null;
    }
    Object minimum = classify(codePoint);
    if (!JS.truthy(numericAllowed) && (minimum == null || JS.lessThan(minimum, LEVEL_REMOVE))) {
      return null;
    }
    Object effective = minimum == null ? onLevel : JS.mathMax(onLevel, minimum);
    return applyAction(effective, token, codePoint);
  }

  /**
   * Carries out the action a numeric reference resolved to.
   *
   * @param action the level to apply
   * @param token the reference, for the error message
   * @param codePoint the code point
   * @return the replacement text, the empty string to remove it, or null to leave it as it is
   */
  private String applyAction(Object action, String token, double codePoint) {
    if (JS.strictEquals(action, LEVEL_ALLOW)) {
      return fromCodePoint(codePoint);
    }
    if (JS.strictEquals(action, LEVEL_REMOVE)) {
      return "";
    }
    if (JS.strictEquals(action, LEVEL_LEAVE)) {
      return null;
    }
    if (JS.strictEquals(action, LEVEL_THROW)) {
      String hex = Integer.toHexString((int) codePoint).toUpperCase(java.util.Locale.ROOT);
      throw JSError.error("[EntityDecoder] Prohibited numeric character reference &" + token
          + "; (U+" + "0".repeat(Math.max(0, 4 - hex.length())) + hex + ")");
    }
    return fromCodePoint(codePoint);
  }

  private static String fromCodePoint(double codePoint) {
    return new String(Character.toChars((int) codePoint));
  }
}
