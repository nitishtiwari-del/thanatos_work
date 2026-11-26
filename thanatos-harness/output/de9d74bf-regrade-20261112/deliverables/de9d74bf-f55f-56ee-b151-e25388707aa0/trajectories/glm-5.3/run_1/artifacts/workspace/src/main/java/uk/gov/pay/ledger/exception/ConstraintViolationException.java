package uk.gov.pay.ledger.exception;

import java.util.List;

/**
 * Signals that a request parameter or entity violated its declared constraints, answered by the
 * service with the messages of the violations, as the original service's bean validation mapper
 * does.
 */
public class ConstraintViolationException extends RuntimeException {

    private final List<String> messages;

    public ConstraintViolationException(List<String> messages) {
        this.messages = List.copyOf(messages);
    }

    public List<String> getMessages() {
        return messages;
    }
}
