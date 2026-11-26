package com.example.accessingdatarest;

import jakarta.ws.rs.core.UriInfo;

/**
 * The absolute base the links of a representation are built on, taken from the request itself.
 */
public final class RequestUris {

	private RequestUris() {
	}

	public static String base(UriInfo uriInfo) {
		String base = uriInfo.getBaseUri().toString();
		return base.endsWith("/") ? base.substring(0, base.length() - 1) : base;
	}
}
