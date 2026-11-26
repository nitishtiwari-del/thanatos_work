package com.example.accessingdatarest;

/**
 * A single {@code sort} instruction: the exported property to order by and its direction.
 */
public record SortOrder(String property, boolean ascending) {
}
