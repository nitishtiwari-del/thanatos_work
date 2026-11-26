/**
 * The library's own exception classes.
 */

/**
 * Signals that a dotenv exception of some sort has occurred.
 */
export class DotenvException extends Error {
  /**
   * Creates a dotenv runtime exception with the specified detail message, or
   * one wrapping a cause, whose `toString()` is the message (as the JDK's
   * `Throwable(Throwable)` constructor does).
   *
   * @param {string|Error} messageOrCause
   */
  constructor(messageOrCause) {
    super(
      typeof messageOrCause === "string" || messageOrCause === null || messageOrCause === undefined
        ? messageOrCause
        : messageOrCause.toString()
    );
    this.name = "DotenvException";
    if (typeof messageOrCause !== "string" && messageOrCause !== null && messageOrCause !== undefined) {
      this.message = messageOrCause.toString();
    }
    this.suppressed = [];
  }

  /** Adds a suppressed error, as `Throwable.addSuppressed` does. */
  addSuppressed(error) {
    this.suppressed.push(error);
  }

  /**
   * The suppressed errors, in the order they were added, as
   * `Throwable.getSuppressed()` returns them.
   *
   * @returns {Error[]}
   */
  getSuppressed() {
    return [...this.suppressed];
  }
}

/**
 * Thrown by every mutating method of the sets returned by `entries`, which are
 * unmodifiable. The JDK's `Collections.unmodifiableSet` throws this without a
 * message.
 */
export class UnsupportedOperationException extends Error {
  constructor() {
    super();
    this.name = "UnsupportedOperationException";
    this.message = null;
  }
}
