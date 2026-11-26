package io.spring.graphql;

import org.joda.time.DateTime;
import org.joda.time.format.ISODateTimeFormat;

/** The timestamp format the original's data fetchers used. */
final class ISO {

  private ISO() {}

  static String dateTime(DateTime value) {
    return ISODateTimeFormat.dateTime().withZoneUTC().print(value);
  }
}
