package com.example.accessingdatarest.rest;

import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.stream.Collectors;

import jakarta.ws.rs.core.UriInfo;

/**
 * The {@code page}, {@code size} and {@code sort} parameters of a collection request.
 *
 * <p>
 * Unparseable or out of range values fall back to the defaults, and sort criteria naming a property
 * that is not part of the representation are dropped. Any other query parameter is kept verbatim so
 * that it reappears in the links of the answer.
 */
public final class PageParameters {

	public static final int DEFAULT_SIZE = 20;
	public static final int MAX_SIZE = 1000;

	private static final String IGNORE_CASE = "ignorecase";

	private final int number;
	private final int size;
	private final List<SortOrder> orders;
	private final List<String> otherParameters;

	private PageParameters(int number, int size, List<SortOrder> orders, List<String> otherParameters) {
		this.number = number;
		this.size = size;
		this.orders = orders;
		this.otherParameters = otherParameters;
	}

	public static PageParameters of(UriInfo uriInfo, List<String> sortableProperties) {
		int number = 0;
		int size = DEFAULT_SIZE;
		List<SortOrder> orders = new ArrayList<>();
		List<String> others = new ArrayList<>();

		for (String parameter : split(uriInfo.getRequestUri().getRawQuery())) {
			int separator = parameter.indexOf('=');
			String name = separator < 0 ? parameter : parameter.substring(0, separator);
			String value = separator < 0 ? "" : decode(parameter.substring(separator + 1));
			switch (name) {
				case "page" -> number = Math.max(number(value, 0), 0);
				case "size" -> size = clamp(number(value, DEFAULT_SIZE));
				case "sort" -> orders.addAll(parseSort(value, sortableProperties));
				default -> others.add(parameter);
			}
		}
		return new PageParameters(number, size, orders, others);
	}

	public int number() {
		return number;
	}

	public int size() {
		return size;
	}

	/** The ordering of the entries as a query clause, or {@code null} when none was asked for. */
	public String orderBy() {
		if (orders.isEmpty()) {
			return null;
		}
		return "order by " + orders.stream().map(SortOrder::clause).collect(Collectors.joining(", "));
	}

	/** Renders the query string of the link pointing at the given page of this request. */
	public String query(int pageNumber) {
		List<String> parameters = new ArrayList<>(otherParameters);
		parameters.add("page=" + pageNumber);
		parameters.add("size=" + size);
		parameters.addAll(sortParameters());
		return String.join("&", parameters);
	}

	/** Folds consecutive orders sharing a direction into a single parameter, as they were read. */
	private List<String> sortParameters() {
		List<String> parameters = new ArrayList<>();
		List<String> properties = new ArrayList<>();
		Direction direction = null;
		for (SortOrder order : orders) {
			if (direction != null && direction != order.direction()) {
				parameters.add(sortParameter(properties, direction));
				properties.clear();
			}
			direction = order.direction();
			properties.add(order.property());
		}
		if (!properties.isEmpty()) {
			parameters.add(sortParameter(properties, direction));
		}
		return parameters;
	}

	private static String sortParameter(List<String> properties, Direction direction) {
		return "sort=" + String.join(",", properties) + "," + direction.name().toLowerCase(Locale.ROOT);
	}

	private static List<SortOrder> parseSort(String value, List<String> sortableProperties) {
		List<String> elements = new ArrayList<>(List.of(value.split(",", -1)));
		boolean ignoreCase = !elements.isEmpty() && elements.get(elements.size() - 1).equalsIgnoreCase(IGNORE_CASE);
		if (ignoreCase) {
			elements.remove(elements.size() - 1);
		}
		Direction direction = null;
		if (!elements.isEmpty()) {
			direction = direction(elements.get(elements.size() - 1));
			if (direction != null) {
				elements.remove(elements.size() - 1);
			}
		}
		List<SortOrder> orders = new ArrayList<>();
		for (String property : elements) {
			if (sortableProperties.contains(property)) {
				orders.add(new SortOrder(property, direction == null ? Direction.ASC : direction,
						ignoreCase));
			}
		}
		return orders;
	}

	private static Direction direction(String element) {
		if ("asc".equalsIgnoreCase(element)) {
			return Direction.ASC;
		}
		return "desc".equalsIgnoreCase(element) ? Direction.DESC : null;
	}

	private static List<String> split(String rawQuery) {
		return rawQuery == null || rawQuery.isEmpty() ? List.of() : List.of(rawQuery.split("&"));
	}

	private static String decode(String value) {
		return URLDecoder.decode(value, StandardCharsets.UTF_8);
	}

	private static int number(String value, int fallback) {
		try {
			return Integer.parseInt(value);
		}
		catch (NumberFormatException ex) {
			return fallback;
		}
	}

	private static int clamp(int size) {
		if (size < 1) {
			return DEFAULT_SIZE;
		}
		return Math.min(size, MAX_SIZE);
	}

	/** A property to sort on, and whether its case is to be left out of the comparison. */
	private record SortOrder(String property, Direction direction, boolean ignoreCase) {

		String clause() {
			return (ignoreCase ? "lower(" + property + ")" : property) + " " + direction.name().toLowerCase(Locale.ROOT);
		}
	}

	private enum Direction {

		ASC, DESC

	}
}
