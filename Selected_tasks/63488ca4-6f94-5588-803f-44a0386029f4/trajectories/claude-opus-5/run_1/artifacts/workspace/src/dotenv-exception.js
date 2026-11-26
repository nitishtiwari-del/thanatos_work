import { JavaError, javaToString } from "./internal/jdk/exceptions.js";

/**
 * Signals that a dotenv exception of some sort has occurred.
 *
 * The argument is either a detail message or the error that caused the failure,
 * in which case the message is that error's Java `toString()` text, as the Java
 * library's `DotenvException(Throwable)` constructor produces it.
 */
export class DotenvException extends JavaError {
  static javaClassName = "io.github.cdimascio.dotenv.DotenvException";

  constructor(messageOrCause = null) {
    const caused = messageOrCause instanceof Error;
    super(caused ? javaToString(messageOrCause) : messageOrCause);
    if (caused) {
      this.cause = messageOrCause;
    }
  }
}
