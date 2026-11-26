package com.example.accessingdatarest;

/**
 * Signals an {@code Accept} header value that is not a media type at all.
 */
public class UnparseableRepresentationTypeException extends RuntimeException {

	public UnparseableRepresentationTypeException(String value) {
		super("Invalid media type \"" + value + "\"");
	}
}
