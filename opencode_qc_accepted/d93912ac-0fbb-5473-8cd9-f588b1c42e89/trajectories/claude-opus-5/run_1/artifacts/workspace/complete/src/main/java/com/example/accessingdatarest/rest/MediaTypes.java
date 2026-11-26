package com.example.accessingdatarest.rest;

import java.util.Arrays;
import java.util.Comparator;
import java.util.List;

import jakarta.ws.rs.core.MediaType;

/**
 * Media types served and consumed by the repository endpoints.
 */
public final class MediaTypes {

	public static final String HAL_JSON = "application/hal+json";
	public static final String ALPS_JSON = "application/alps+json";
	public static final String JSON_SCHEMA = "application/schema+json";
	public static final String URI_LIST = "text/uri-list";
	public static final String MERGE_PATCH_JSON = "application/merge-patch+json";
	public static final String JSON_PATCH_JSON = "application/json-patch+json";

	public static final MediaType HAL_JSON_TYPE = MediaType.valueOf(HAL_JSON);
	public static final MediaType ALPS_JSON_TYPE = MediaType.valueOf(ALPS_JSON);
	public static final MediaType JSON_SCHEMA_TYPE = MediaType.valueOf(JSON_SCHEMA);
	public static final MediaType URI_LIST_TYPE = MediaType.valueOf(URI_LIST);

	/** Representations of an entity, in order of preference. */
	public static final List<MediaType> ENTITY_TYPES = List.of(HAL_JSON_TYPE, MediaType.APPLICATION_JSON_TYPE);

	/** Representations of the collection, which is the only document also written as a list of URIs. */
	public static final List<MediaType> COLLECTION_TYPES = List.of(HAL_JSON_TYPE, MediaType.APPLICATION_JSON_TYPE,
			URI_LIST_TYPE);

	/** Representations of the profile index, in order of preference. */
	public static final List<MediaType> PROFILE_TYPES = List.of(HAL_JSON_TYPE, MediaType.APPLICATION_JSON_TYPE,
			JSON_SCHEMA_TYPE);

	/** Payload formats accepted by a partial update. */
	public static final List<String> PATCH_TYPES = List.of(MERGE_PATCH_JSON, JSON_PATCH_JSON,
			MediaType.APPLICATION_JSON);

	private MediaTypes() {
	}

	public static boolean isJson(MediaType type) {
		return type != null && "application".equals(type.getType())
				&& ("json".equals(type.getSubtype()) || type.getSubtype().endsWith("+json"));
	}

	public static boolean isJsonPatch(MediaType type) {
		return type != null && "application".equals(type.getType()) && "json-patch+json".equals(type.getSubtype());
	}

	/** The formats stated by an {@code Accept} header, the most wanted first. */
	public static List<MediaType> accepted(String header) {
		if (header == null || header.isBlank()) {
			return List.of(MediaType.WILDCARD_TYPE);
		}
		return Arrays.stream(header.split(",")).map(String::trim).map(MediaType::valueOf)
				.sorted(Comparator.comparingDouble(MediaTypes::quality).reversed()).toList();
	}

	private static double quality(MediaType type) {
		String quality = type.getParameters().get("q");
		return quality == null ? 1.0 : Double.parseDouble(quality);
	}
}
