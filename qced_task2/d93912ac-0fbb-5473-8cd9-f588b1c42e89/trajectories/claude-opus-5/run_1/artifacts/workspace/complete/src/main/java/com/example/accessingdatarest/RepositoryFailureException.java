package com.example.accessingdatarest;

import java.util.List;

/**
 * Signals a request the repository refused, carrying the message describing the refusal and the
 * chain of causes behind it.
 */
public class RepositoryFailureException extends RuntimeException {

	/** How much of a value a report quotes before saying only that there was more of it. */
	private static final int QUOTED_LENGTH = 100;

	private final int status;

	private final List<String> causes;

	public RepositoryFailureException(int status, String message, List<String> causes) {
		super(message);
		this.status = status;
		this.causes = List.copyOf(causes);
	}

	public int status() {
		return status;
	}

	public List<String> causes() {
		return causes;
	}

	/** The failure to convert a path segment into the identifier a repository is keyed by. */
	public static RepositoryFailureException notAnIdentifier(String value) {
		return new RepositoryFailureException(500,
				"Failed to convert from type [java.lang.String] to type [java.lang.Long] for value ["
						+ concise(value) + "]",
				List.of("For input string: \"" + value + "\""));
	}

	private static String concise(String value) {
		return value.length() > QUOTED_LENGTH
				? value.substring(0, QUOTED_LENGTH) + " (truncated)..."
				: value;
	}

	/** An attempt to write a row the repository no longer holds. */
	public static RepositoryFailureException vanished(long identifier) {
		String message = "Row was updated or deleted by another transaction (or unsaved-value "
				+ "mapping was incorrect): [" + Person.class.getName() + "#" + identifier + "]";
		return new RepositoryFailureException(409, message, List.of(message));
	}
}
