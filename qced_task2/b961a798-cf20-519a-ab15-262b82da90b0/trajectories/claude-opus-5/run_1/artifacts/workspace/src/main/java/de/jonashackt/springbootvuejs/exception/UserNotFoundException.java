package de.jonashackt.springbootvuejs.exception;

/**
 * Thrown when no user is stored under the requested id - the request is answered with HTTP 404.
 */
public class UserNotFoundException extends RuntimeException {
    public UserNotFoundException() {
        super();
    }

    public UserNotFoundException(String message) {
        super(message);
    }

    public UserNotFoundException(String message, Throwable cause) {
        super(message, cause);
    }
}
