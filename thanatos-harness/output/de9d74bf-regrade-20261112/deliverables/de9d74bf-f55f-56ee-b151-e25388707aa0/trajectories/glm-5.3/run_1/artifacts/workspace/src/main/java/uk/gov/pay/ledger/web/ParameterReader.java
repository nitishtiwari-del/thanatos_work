package uk.gov.pay.ledger.web;

import java.text.ParseException;

/**
 * The reading of a media type's parameters, as Jersey's HttpHeaderReader reads them from either
 * a header or one element of a comma separated list.
 */
interface ParameterReader {

    boolean hasNext();

    boolean hasNextSeparator(char separator, boolean skipWhiteSpace);

    void nextSeparator(char separator) throws ParseException;

    void next() throws ParseException;

    String nextToken() throws ParseException;

    String nextTokenOrQuotedString() throws ParseException;
}
