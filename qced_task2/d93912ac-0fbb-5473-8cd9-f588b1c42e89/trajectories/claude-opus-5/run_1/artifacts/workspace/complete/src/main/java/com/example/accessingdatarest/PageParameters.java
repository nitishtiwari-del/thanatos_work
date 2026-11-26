package com.example.accessingdatarest;

import jakarta.ws.rs.core.MultivaluedMap;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.StringJoiner;

/**
 * The {@code page}, {@code size} and {@code sort} request parameters of a collection resource,
 * together with the query strings that the navigational links of a page are rendered with.
 */
public final class PageParameters {

	public static final int DEFAULT_SIZE = 20;
	public static final int MAX_SIZE = 1000;

	/** Only properties that are part of the exported representation can be sorted on. */
	private static final Set<String> SORTABLE_PROPERTIES = Set.of("firstName", "lastName");

	private static final Set<String> PAGING_PARAMETERS = Set.of("page", "size", "sort");

	private final int number;
	private final int size;
	private final List<SortOrder> orders;
	private final String unpagedQuery;

	private PageParameters(int number, int size, List<SortOrder> orders, String unpagedQuery) {
		this.number = number;
		this.size = size;
		this.orders = orders;
		this.unpagedQuery = unpagedQuery;
	}

	public static PageParameters of(MultivaluedMap<String, String> parameters, String rawQuery) {
		return new PageParameters(parseNumber(parameters.getFirst("page")),
				parseSize(parameters.getFirst("size")), parseOrders(parameters.get("sort")),
				withoutPagingParameters(rawQuery));
	}

	public int number() {
		return number;
	}

	public int size() {
		return size;
	}

	public int offset() {
		return number * size;
	}

	public List<SortOrder> orders() {
		return orders;
	}

	public int totalPages(long totalElements) {
		return (int) Math.ceil((double) totalElements / size);
	}

	/** The query string identifying the given page of this collection, sort instructions included. */
	public String query(int pageNumber) {
		StringJoiner joiner = new StringJoiner("&");
		if (!unpagedQuery.isEmpty()) {
			joiner.add(unpagedQuery);
		}
		joiner.add("page=" + pageNumber);
		joiner.add("size=" + size);
		sortParameters().forEach(joiner::add);
		return joiner.toString();
	}

	/**
	 * Consecutive orders sharing a direction are rendered as a single {@code sort} parameter, the
	 * direction trailing the properties it applies to.
	 */
	private List<String> sortParameters() {
		List<String> parameters = new ArrayList<>();
		for (int i = 0; i < orders.size();) {
			boolean ascending = orders.get(i).ascending();
			StringJoiner properties = new StringJoiner(",");
			while (i < orders.size() && orders.get(i).ascending() == ascending) {
				properties.add(orders.get(i++).property());
			}
			parameters.add("sort=" + properties + (ascending ? ",asc" : ",desc"));
		}
		return parameters;
	}

	private static int parseNumber(String value) {
		try {
			return Math.max(0, Integer.parseInt(value));
		}
		catch (NumberFormatException | NullPointerException ex) {
			return 0;
		}
	}

	private static int parseSize(String value) {
		int size;
		try {
			size = Integer.parseInt(value);
		}
		catch (NumberFormatException | NullPointerException ex) {
			return DEFAULT_SIZE;
		}
		return size < 1 ? DEFAULT_SIZE : Math.min(size, MAX_SIZE);
	}

	private static List<SortOrder> parseOrders(List<String> values) {
		List<SortOrder> orders = new ArrayList<>();
		for (String value : values == null ? List.<String>of() : values) {
			if (value.isBlank()) {
				continue;
			}
			String[] elements = value.split(",", -1);
			if (elements.length > 1 && "ignorecase".equalsIgnoreCase(elements[elements.length - 1])) {
				elements = Arrays.copyOf(elements, elements.length - 1);
			}
			Boolean ascending = direction(elements[elements.length - 1]);
			int properties = ascending == null ? elements.length : elements.length - 1;
			for (int i = 0; i < properties; i++) {
				if (SORTABLE_PROPERTIES.contains(elements[i])) {
					orders.add(new SortOrder(elements[i], ascending == null || ascending));
				}
			}
		}
		return List.copyOf(orders);
	}

	private static Boolean direction(String element) {
		String direction = element.toLowerCase(Locale.ENGLISH);
		if ("asc".equals(direction)) {
			return Boolean.TRUE;
		}
		return "desc".equals(direction) ? Boolean.FALSE : null;
	}

	private static String withoutPagingParameters(String rawQuery) {
		if (rawQuery == null || rawQuery.isEmpty()) {
			return "";
		}
		StringJoiner joiner = new StringJoiner("&");
		for (String parameter : rawQuery.split("&")) {
			int separator = parameter.indexOf('=');
			String name = separator < 0 ? parameter : parameter.substring(0, separator);
			if (!PAGING_PARAMETERS.contains(name)) {
				joiner.add(parameter);
			}
		}
		return joiner.toString();
	}
}
