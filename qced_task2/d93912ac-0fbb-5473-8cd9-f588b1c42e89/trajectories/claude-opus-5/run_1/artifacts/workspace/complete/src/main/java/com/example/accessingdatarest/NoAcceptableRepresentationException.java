package com.example.accessingdatarest;

import java.util.List;

/**
 * Signals that none of the representations a resource offers was acceptable to the client.
 */
public class NoAcceptableRepresentationException extends RuntimeException {

	private final List<String> offered;

	public NoAcceptableRepresentationException(List<String> offered) {
		super("Could not find acceptable representation");
		this.offered = List.copyOf(offered);
	}

	/** The representations advertised back to the client in the {@code Accept} response header. */
	public List<String> offered() {
		return offered;
	}
}
