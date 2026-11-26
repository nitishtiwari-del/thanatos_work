package org.formulajs.cli;

import org.formulajs.js.JSException;

/** An error in a request itself, which the command answers with rather than running an operation. */
public final class RequestError extends JSException {
  private static final long serialVersionUID = 1L;

  public RequestError(String message) {
    super("RequestError", message);
  }
}
