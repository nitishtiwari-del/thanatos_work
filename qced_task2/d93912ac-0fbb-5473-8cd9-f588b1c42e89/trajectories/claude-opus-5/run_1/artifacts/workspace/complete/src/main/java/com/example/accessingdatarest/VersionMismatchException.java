package com.example.accessingdatarest;

/**
 * Signals a conditional write naming a version the entity it addresses does not carry.
 */
public class VersionMismatchException extends RuntimeException {

	private final String tag;

	public VersionMismatchException(String tag) {
		super("ETag doesn't match");
		this.tag = tag.startsWith("\"") ? tag : '"' + tag + '"';
	}

	public String tag() {
		return tag;
	}
}
