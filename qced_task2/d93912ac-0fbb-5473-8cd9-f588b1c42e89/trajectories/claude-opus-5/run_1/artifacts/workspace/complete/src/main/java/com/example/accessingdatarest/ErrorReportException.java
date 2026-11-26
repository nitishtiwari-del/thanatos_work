package com.example.accessingdatarest;

/**
 * Signals a request the service has no answer for, to be reported with the generic failure report
 * naming the status and the path.
 */
public class ErrorReportException extends RuntimeException {

	private final int status;

	public ErrorReportException(int status) {
		super(ErrorRepresentations.reason(status));
		this.status = status;
	}

	public int status() {
		return status;
	}
}
