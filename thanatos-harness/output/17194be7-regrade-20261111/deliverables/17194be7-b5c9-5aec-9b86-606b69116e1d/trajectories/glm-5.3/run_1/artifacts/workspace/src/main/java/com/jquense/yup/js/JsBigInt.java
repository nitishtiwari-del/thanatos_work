// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.math.BigInteger;

/** A JavaScript {@code bigint} value, kept as its decimal digits plus sign as the request encoding spells it. */
public final class JsBigInt {
  private final String digits;

  private JsBigInt(String digits) {
    this.digits = digits;
  }

  public static JsBigInt of(String digits) {
    return new JsBigInt(digits);
  }

  public String digits() {
    return digits;
  }

  public BigInteger value() {
    return digits.startsWith("-") ? new BigInteger(digits.substring(1)).negate() : new BigInteger(digits);
  }

  @Override
  public String toString() {
    return digits;
  }
}
