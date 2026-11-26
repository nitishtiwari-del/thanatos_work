// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from @nodable/entities, MIT licensed.

package io.github.naturalintelligence.fastxml.entities;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsNumbers;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Set;

/**
 * A single pass, zero regex entity decoder for XML and HTML content: it scans for '&',
 * reads to the next ';' and resolves the reference through the input, external and base
 * maps, with numeric character references classified by the XML version, and with the
 * registration hooks, remove and leave sets and security limits of the original.
 */
public final class EntityDecoder {

  /** The action constants of the onExternalEntity and onInputEntity hooks. */
  public static final String ACTION_ALLOW = "allow";
  public static final String ACTION_BLOCK = "block";
  public static final String ACTION_THROW = "throw";

  private static final String TIER_EXTERNAL = "external";
  private static final String TIER_BASE = "base";
  private static final String TIER_ALL = "all";

  /** The severity order of the numeric character reference actions. */
  private static final int LEVEL_ALLOW = 0;
  private static final int LEVEL_LEAVE = 1;
  private static final int LEVEL_REMOVE = 2;
  private static final int LEVEL_THROW = 3;

  /** The characters an entity name may not contain. */
  private static final String SPECIAL_CHARS = "!?\\/[]$%{}^&*()<>|+";

  private final double maxTotalExpansions;
  private final double maxExpandedLength;
  private final JsFunction postCheck;
  private final Set<String> limitTiers;
  private final boolean numericAllowed;
  private final LinkedHashMap<String, String> baseMap;
  private final JsFunction onExternalEntity;
  private final JsFunction onInputEntity;
  private final Set<String> removeSet;
  private final Set<String> leaveSet;
  private double ncrXmlVersion;
  private final int ncrOnLevel;
  private final int ncrNullLevel;

  private LinkedHashMap<String, String> externalMap = new LinkedHashMap<>();
  private LinkedHashMap<String, String> inputMap = new LinkedHashMap<>();
  private int totalExpansions;
  private int expandedLength;

  /** Creates the decoder the constructor EntityDecoder(options) creates. */
  public EntityDecoder(JsObject options) {
    JsValue limit = options == null ? JsValue.UNDEFINED : options.get("limit");
    JsObject limitObject = limit != null && limit.isObject() && !limit.isArray()
        ? limit.asObject() : null;
    double expansions = limitObject != null ? limitObject.get("maxTotalExpansions").toNumber()
        : Double.NaN;
    maxTotalExpansions = expansions == expansions && expansions != 0 ? expansions : 0;
    double length = limitObject != null ? limitObject.get("maxExpandedLength").toNumber()
        : Double.NaN;
    maxExpandedLength = length == length && length != 0 ? length : 0;
    JsValue postCheckValue = options == null ? JsValue.UNDEFINED : options.get("postCheck");
    postCheck = postCheckValue.isFunction() ? postCheckValue.asFunction() : null;
    JsValue tiers = limitObject == null ? JsValue.UNDEFINED
        : limitObject.get("applyLimitsTo");
    limitTiers = parseLimitTiers(tiers);
    JsValue numeric = options == null ? JsValue.UNDEFINED : options.get("numericAllowed");
    numericAllowed = numeric.isUndefined() || numeric.isNull() || numeric.truthy();
    LinkedHashMap<String, String> base = EntityMaps.xml();
    if (options != null) {
      mergeInto(base, options.get("namedEntities"));
    }
    baseMap = base;
    removeSet = readNameSet(options, "remove");
    leaveSet = readNameSet(options, "leave");
    JsValue ncr = options == null ? JsValue.UNDEFINED : options.get("ncr");
    double version = 1.0;
    int onLevel = LEVEL_ALLOW;
    int nullLevel = LEVEL_REMOVE;
    if (ncr.isObject() && !ncr.isArray()) {
      JsObject ncrObject = ncr.asObject();
      version = ncrObject.get("xmlVersion").asNumber() == 1.1 ? 1.1 : 1.0;
      onLevel = ncrLevel(ncrObject.get("onNCR"), LEVEL_ALLOW);
      nullLevel = Math.max(ncrLevel(ncrObject.get("nullNCR"), LEVEL_REMOVE), LEVEL_REMOVE);
    }
    ncrXmlVersion = version;
    ncrOnLevel = onLevel;
    ncrNullLevel = nullLevel;
    JsValue externalHook = options == null ? JsValue.UNDEFINED : options.get("onExternalEntity");
    onExternalEntity = externalHook.isFunction() ? externalHook.asFunction() : null;
    JsValue inputHook = options == null ? JsValue.UNDEFINED : options.get("onInputEntity");
    onInputEntity = inputHook.isFunction() ? inputHook.asFunction() : null;
  }

  /** Creates a decoder with the given base map, used by the parser's default setup. */
  public EntityDecoder(LinkedHashMap<String, String> namedEntities, JsValue numericAllowed,
      double maxTotalExpansions, double maxExpandedLength, String applyLimitsTo,
      JsFunction onInputEntity) {
    this.maxTotalExpansions = maxTotalExpansions == 0 ? 0 : maxTotalExpansions;
    this.maxExpandedLength = maxExpandedLength == 0 ? 0 : maxExpandedLength;
    this.postCheck = null;
    this.limitTiers = parseLimitTiers(JsValue.of(applyLimitsTo));
    this.numericAllowed = !(numericAllowed != null && !numericAllowed.isUndefined())
        || numericAllowed.truthy();
    LinkedHashMap<String, String> base = EntityMaps.xml();
    if (namedEntities != null) {
      mergeInto(base, namedEntities);
    }
    this.baseMap = base;
    this.removeSet = new HashSet<>();
    this.leaveSet = new HashSet<>();
    this.ncrXmlVersion = 1.0;
    this.ncrOnLevel = LEVEL_ALLOW;
    this.ncrNullLevel = LEVEL_REMOVE;
    this.onExternalEntity = null;
    this.onInputEntity = onInputEntity;
  }

  /** Reads the onNCR or nullNCR level of the configuration. */
  private static int ncrLevel(JsValue value, int fallback) {
    if (!value.isString()) {
      return fallback;
    }
    switch (value.asString()) {
      case "allow": return LEVEL_ALLOW;
      case "leave": return LEVEL_LEAVE;
      case "remove": return LEVEL_REMOVE;
      case "throw": return LEVEL_THROW;
      default: return fallback;
    }
  }

  /** Reads the remove or leave list of names from the options. */
  private static Set<String> readNameSet(JsObject options, String name) {
    Set<String> set = new HashSet<>();
    if (options == null) {
      return set;
    }
    JsValue value = options.get(name);
    if (value.isArray()) {
      for (JsValue member : value.elementList()) {
        if (member.isString()) {
          set.add(member.asString());
        }
      }
    }
    return set;
  }

  /** Resolves the applyLimitsTo option into the set of tiers the limits count. */
  private static Set<String> parseLimitTiers(JsValue raw) {
    Set<String> tiers = new HashSet<>();
    if (raw == null || raw.isUndefined() || !raw.truthy()) {
      tiers.add(TIER_EXTERNAL);
      return tiers;
    }
    if (raw.isString()) {
      String value = raw.asString();
      if (TIER_ALL.equals(value)) {
        tiers.add(TIER_ALL);
      } else if (TIER_BASE.equals(value)) {
        tiers.add(TIER_BASE);
      } else {
        tiers.add(TIER_EXTERNAL);
      }
      return tiers;
    }
    if (raw.isArray()) {
      for (JsValue member : raw.elementList()) {
        if (member.isString()) {
          tiers.add(member.asString());
        }
      }
      return tiers;
    }
    tiers.add(TIER_EXTERNAL);
    return tiers;
  }

  /** Merges a map's string values, and the val of its {regex, val} shaped values. */
  private static void mergeInto(LinkedHashMap<String, String> target,
      LinkedHashMap<String, String> map) {
    if (map == null) {
      return;
    }
    target.putAll(map);
  }

  /** Merges a value's entries, and the val of its {regex, val} shaped values. */
  private static void mergeInto(LinkedHashMap<String, String> target, JsValue map) {
    if (map == null || !map.truthy()) {
      return;
    }
    for (String key : keysOf(map)) {
      JsValue raw = map.get(key);
      if (raw.isString()) {
        target.put(key, raw.asString());
      } else if (raw.isObject() && !raw.isArray()) {
        JsValue val = raw.asObject().get("val");
        if (val.isString()) {
          target.put(key, val.asString());
        }
      }
    }
  }

  /** Returns the keys the runtime's Object.keys returns for the value. */
  private static java.util.List<String> keysOf(JsValue value) {
    java.util.List<String> keys = new java.util.ArrayList<>();
    if (value.isString()) {
      for (int i = 0; i < value.asString().length(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isArray()) {
      for (int i = 0; i < value.asArray().size(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isObject()) {
      keys.addAll(value.asObject().keys());
    }
    return keys;
  }

  // ------------------------------------------------------------------
  // Registration
  // ------------------------------------------------------------------

  /** Replaces the persistent external entities with the map's string values. */
  public void setExternalEntities(JsValue map) {
    if (map != null && map.truthy()) {
      for (String key : keysOf(map)) {
        validateEntityName(key);
      }
    }
    LinkedHashMap<String, String> flat = new LinkedHashMap<>();
    mergeInto(flat, map);
    if (onExternalEntity == null) {
      externalMap = flat;
      return;
    }
    LinkedHashMap<String, String> filtered = new LinkedHashMap<>();
    for (String key : flat.keySet()) {
      if (applyRegistrationHook(onExternalEntity, key, flat.get(key), "external")) {
        filtered.put(key, flat.get(key));
      }
    }
    externalMap = filtered;
  }

  /** Adds a single persistent external entity. */
  public void addExternalEntity(String key, String value) {
    validateEntityName(key);
    if (value != null && value.indexOf('&') == -1
        && applyRegistrationHook(onExternalEntity, key, value, "external")) {
      externalMap.put(key, value);
    }
  }

  /** Injects the DOCTYPE entities of the current document and resets the counters. */
  public void addInputEntities(JsValue map) {
    totalExpansions = 0;
    expandedLength = 0;
    LinkedHashMap<String, String> flat = new LinkedHashMap<>();
    mergeInto(flat, map);
    if (onInputEntity == null) {
      inputMap = flat;
      return;
    }
    LinkedHashMap<String, String> filtered = new LinkedHashMap<>();
    for (String key : flat.keySet()) {
      if (applyRegistrationHook(onInputEntity, key, flat.get(key), "input")) {
        filtered.put(key, flat.get(key));
      }
    }
    inputMap = filtered;
  }

  /** Applies a registration hook, returning true when the entity is accepted. */
  private boolean applyRegistrationHook(JsFunction hook, String name, String value,
      String context) {
    if (hook == null) {
      return true;
    }
    JsValue action = hook.call(JsValue.of(name), JsValue.of(value));
    if (action.isString() && ACTION_BLOCK.equals(action.asString())) {
      return false;
    }
    if (action.isString() && ACTION_THROW.equals(action.asString())) {
      throw JsError.error("[EntityDecoder] Registration of " + context + " entity \"&" + name
          + ";\" was rejected by hook");
    }
    return true;
  }

  /** Wipes the input entities and resets the per document counters. */
  public void reset() {
    inputMap = new LinkedHashMap<>();
    totalExpansions = 0;
    expandedLength = 0;
  }

  /** Updates the XML version that classifies numeric character references. */
  public void setXmlVersion(double version) {
    ncrXmlVersion = version == 1.1 ? 1.1 : 1.0;
  }

  /** Throws the error the decoder reports for an invalid entity name. */
  static void validateEntityName(String name) {
    if (name != null && !name.isEmpty() && name.charAt(0) == '#') {
      throw JsError.error("[EntityReplacer] Invalid character '#' in entity name: \"" + name
          + "\"");
    }
    if (name != null) {
      for (int i = 0; i < name.length(); i++) {
        char ch = name.charAt(i);
        if (SPECIAL_CHARS.indexOf(ch) >= 0) {
          throw JsError.error("[EntityReplacer] Invalid character '" + ch
              + "' in entity name: \"" + name + "\"");
        }
      }
    }
  }

  // ------------------------------------------------------------------
  // Decoding
  // ------------------------------------------------------------------

  /**
   * Replaces every entity reference in the string, resolving named references through
   * the input, external and base maps and numeric references by their code point.
   */
  public JsValue decode(JsValue value) {
    if (!value.isString()) {
      return value;
    }
    return decode(value.asString());
  }

  /** Replaces every entity reference in the string. */
  public JsValue decode(String str) {
    if (str == null || str.isEmpty()) {
      return JsValue.of(str);
    }
    if (str.indexOf('&') == -1) {
      return JsValue.of(str);
    }
    StringBuilder out = new StringBuilder(str.length());
    int len = str.length();
    int last = 0;
    int i = 0;
    boolean replaced = false;
    boolean limitExpansions = maxTotalExpansions > 0;
    boolean limitLength = maxExpandedLength > 0;
    boolean checkLimits = limitExpansions || limitLength;
    while (i < len) {
      if (str.charAt(i) != '&') {
        i++;
        continue;
      }
      int j = i + 1;
      while (j < len && str.charAt(j) != ';' && (j - i) <= 32) {
        j++;
      }
      if (j >= len || str.charAt(j) != ';') {
        i++;
        continue;
      }
      String token = str.substring(i + 1, j);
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
        String ncr = resolveNcr(token);
        if (ncr == null) {
          i++;
          continue;
        }
        replacement = ncr;
        tier = TIER_BASE;
      } else {
        Resolved resolved = resolveName(token);
        if (resolved == null) {
          i++;
          continue;
        }
        replacement = resolved.value;
        tier = resolved.tier;
      }
      replaced = true;
      out.append(str, last, i).append(replacement);
      last = j + 1;
      i = last;
      if (checkLimits && tierCounts(tier)) {
        if (limitExpansions) {
          totalExpansions++;
          if (totalExpansions > maxTotalExpansions) {
            throw JsError.error("[EntityReplacer] Entity expansion count limit exceeded: "
                + totalExpansions + " > " + JsNumbers.numberToString(maxTotalExpansions));
          }
        }
        if (limitLength) {
          int delta = replacement.length() - (token.length() + 2);
          if (delta > 0) {
            expandedLength += delta;
            if (expandedLength > maxExpandedLength) {
              throw JsError.error("[EntityReplacer] Expanded content length limit exceeded: "
                  + expandedLength + " > " + JsNumbers.numberToString(maxExpandedLength));
            }
          }
        }
      }
    }
    if (!replaced) {
      return postCheck(JsValue.of(str), str);
    }
    if (last < len) {
      out.append(str, last, len);
    }
    return postCheck(JsValue.of(out.toString()), str);
  }

  /** Applies the postCheck hook, or returns the value as it is. */
  private JsValue postCheck(JsValue result, String original) {
    if (postCheck == null) {
      return result;
    }
    return postCheck.call(result, JsValue.of(original));
  }

  /** Returns true when an entity of the tier counts against the limits. */
  private boolean tierCounts(String tier) {
    if (limitTiers.contains(TIER_ALL)) {
      return true;
    }
    return limitTiers.contains(tier);
  }

  /** Resolves a named entity, preferring the input, then the external, then the base map. */
  private Resolved resolveName(String name) {
    if (inputMap.containsKey(name)) {
      return new Resolved(inputMap.get(name), TIER_EXTERNAL);
    }
    if (externalMap.containsKey(name)) {
      return new Resolved(externalMap.get(name), TIER_EXTERNAL);
    }
    if (baseMap.containsKey(name)) {
      return new Resolved(baseMap.get(name), TIER_BASE);
    }
    return null;
  }

  /** A resolved entity value together with the tier its limits belong to. */
  private static final class Resolved {
    final String value;
    final String tier;

    Resolved(String value, String tier) {
      this.value = value;
      this.tier = tier;
    }
  }

  /** Resolves a numeric character reference, or returns null to leave it as it is. */
  private String resolveNcr(String token) {
    double cp;
    if (token.length() > 1 && (token.charAt(1) == 'x' || token.charAt(1) == 'X')) {
      cp = JsNumbers.parseInteger(token.substring(2), 16);
    } else {
      cp = JsNumbers.parseInteger(token.substring(1), 10);
    }
    if (cp != cp || cp < 0 || cp > 0x10FFFF) {
      return null;
    }
    int codePoint = (int) cp;
    int minimum = classifyNcr(codePoint);
    if (!numericAllowed && minimum < LEVEL_REMOVE) {
      return null;
    }
    int effective = minimum == -1 ? ncrOnLevel : Math.max(ncrOnLevel, minimum);
    return applyNcrAction(effective, token, codePoint);
  }

  /** Returns the minimum action a code point imposes, or -1 when it imposes none. */
  private int classifyNcr(int cp) {
    if (cp == 0) {
      return ncrNullLevel;
    }
    if (cp >= 0xD800 && cp <= 0xDFFF) {
      return LEVEL_REMOVE;
    }
    if (ncrXmlVersion == 1.0 && cp >= 0x01 && cp <= 0x1F
        && cp != 0x09 && cp != 0x0A && cp != 0x0D) {
      return LEVEL_REMOVE;
    }
    return -1;
  }

  /** Applies the action a numeric character reference resolved to. */
  private String applyNcrAction(int action, String token, int cp) {
    switch (action) {
      case LEVEL_ALLOW:
        return new String(Character.toChars(cp));
      case LEVEL_REMOVE:
        return "";
      case LEVEL_LEAVE:
        return null;
      case LEVEL_THROW:
        throw JsError.error("[EntityDecoder] Prohibited numeric character reference &" + token
            + "; (U+" + String.format("%04X", cp) + ")");
      default:
        return new String(Character.toChars(cp));
    }
  }
}
