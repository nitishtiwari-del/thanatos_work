package com.example.accessingdatarest;

/**
 * Signals that a resource the repository would be able to expose does not exist. Such a request is
 * answered with a bare status, without a report describing it.
 */
public class ResourceNotFoundException extends RuntimeException {

	public ResourceNotFoundException() {
		super("Resource not found");
	}
}
