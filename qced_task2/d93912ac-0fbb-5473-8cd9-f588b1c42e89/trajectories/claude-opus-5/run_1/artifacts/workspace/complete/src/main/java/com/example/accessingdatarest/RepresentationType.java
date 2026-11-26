package com.example.accessingdatarest;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * A media type as it appears in an {@code Accept} header: the type, the subtype and whatever
 * parameters trailed them, kept verbatim so that a chosen type can be echoed back unchanged.
 */
public record RepresentationType(String type, String subtype, String parameters, double quality) {

	public static final String HAL_JSON = "application/hal+json";
	public static final String VND_HAL_JSON = "application/vnd.hal+json";
	public static final String JSON = "application/json";
	public static final String ALPS_JSON = "application/alps+json";
	public static final String SCHEMA_JSON = "application/schema+json";
	public static final String JSON_PATCH = "application/json-patch+json";
	public static final String MERGE_PATCH = "application/merge-patch+json";
	public static final String HAL_FORMS_JSON = "application/prs.hal-forms+json";
	public static final String URI_LIST = "text/uri-list";

	/** The representations a repository resource can be rendered as, most preferred first. */
	public static final List<String> REPOSITORY_TYPES = List.of(HAL_JSON, VND_HAL_JSON, JSON);

	/**
	 * Parses an {@code Accept} header value. A header the specification does not allow, such as a
	 * wildcard type with a concrete subtype, is rejected.
	 */
	public static List<RepresentationType> parseAll(String header) {
		if (header == null || header.isBlank()) {
			return List.of();
		}
		List<RepresentationType> types = new ArrayList<>();
		for (String entry : header.split(",")) {
			types.add(parse(entry.trim()));
		}
		types.sort((left, right) -> Double.compare(right.quality, left.quality));
		return types;
	}

	private static RepresentationType parse(String entry) {
		int parameterStart = entry.indexOf(';');
		String fullType = parameterStart < 0 ? entry : entry.substring(0, parameterStart);
		String parameters = parameterStart < 0 ? "" : entry.substring(parameterStart);
		int separator = fullType.indexOf('/');
		if (separator < 0) {
			throw new UnparseableRepresentationTypeException(entry);
		}
		String type = fullType.substring(0, separator).trim().toLowerCase(Locale.ENGLISH);
		String subtype = fullType.substring(separator + 1).trim().toLowerCase(Locale.ENGLISH);
		if (type.isEmpty() || subtype.isEmpty() || ("*".equals(type) && !"*".equals(subtype))) {
			throw new UnparseableRepresentationTypeException(entry);
		}
		return new RepresentationType(type, subtype, parameters, quality(parameters));
	}

	private static double quality(String parameters) {
		for (String parameter : parameters.split(";")) {
			String trimmed = parameter.trim();
			if (trimmed.startsWith("q=")) {
				try {
					return Double.parseDouble(trimmed.substring(2));
				}
				catch (NumberFormatException ex) {
					return 1.0d;
				}
			}
		}
		return 1.0d;
	}

	private String parameter(String name) {
		for (String parameter : parameters.split(";")) {
			String trimmed = parameter.trim();
			if (trimmed.regionMatches(true, 0, name + "=", 0, name.length() + 1)) {
				return trimmed.substring(name.length() + 1);
			}
		}
		return null;
	}

	/** Whether this type names a family of representations rather than one of them. */
	public boolean isWildcard() {
		return "*".equals(type) || "*".equals(subtype) || subtype.startsWith("*+");
	}

	public boolean matches(String mediaType) {
		return mediaType.equals(type + '/' + subtype);
	}

	/** Whether the family this type names has the given media type in it. */
	public boolean covers(String mediaType) {
		String[] parts = mediaType.split("/", 2);
		if (!"*".equals(type) && !type.equals(parts[0])) {
			return false;
		}
		if ("*".equals(subtype)) {
			return true;
		}
		String suffix = subtype.substring(1);
		return subtype.startsWith("*+")
				&& (parts[1].endsWith(suffix) || parts[1].equals(suffix.substring(1)));
	}

	/** Whether a JSON serialiser is able to write this type at all. */
	public boolean isJsonCompatible() {
		return "application".equals(type) && ("json".equals(subtype) || subtype.endsWith("+json"));
	}

	public boolean isHtmlCompatible() {
		return "text".equals(type) && ("html".equals(subtype) || "*".equals(subtype));
	}

	/** Whether a representation of this type can be written at all, charset and all. */
	public boolean isWritable() {
		String charset = parameter("charset");
		return charset == null || charset.equalsIgnoreCase("UTF-8");
	}

	/**
	 * The written form of the type, refused if it asks for an encoding representations are not
	 * written in.
	 */
	public String writableValue() {
		if (!isWritable()) {
			throw new ErrorReportException(500);
		}
		return value();
	}

	/** The written form of the type, parameters other than the quality value included. */
	public String value() {
		StringBuilder value = new StringBuilder(type).append('/').append(subtype);
		for (String parameter : parameters.split(";")) {
			String trimmed = parameter.trim();
			if (!trimmed.isEmpty() && !trimmed.startsWith("q=")) {
				value.append(';').append(trimmed);
			}
		}
		return value.toString();
	}
}
