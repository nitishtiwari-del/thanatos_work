package uk.gov.pay.ledger.queue;

/**
 * Signals that a request against the payment event queue failed, as the original service's
 * shared queue client does.
 */
public class QueueException extends Exception {

    public QueueException() {
        super();
    }

    public QueueException(String message) {
        super(message);
    }
}
