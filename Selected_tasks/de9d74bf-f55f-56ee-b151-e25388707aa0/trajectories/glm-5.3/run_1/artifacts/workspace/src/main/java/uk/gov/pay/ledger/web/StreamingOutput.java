package uk.gov.pay.ledger.web;

import java.io.IOException;
import java.io.OutputStream;

/**
 * A response entity that writes itself to the response output stream, as the original service's
 * CSV download does.
 */
@FunctionalInterface
public interface StreamingOutput {

    void write(OutputStream output) throws IOException;
}
