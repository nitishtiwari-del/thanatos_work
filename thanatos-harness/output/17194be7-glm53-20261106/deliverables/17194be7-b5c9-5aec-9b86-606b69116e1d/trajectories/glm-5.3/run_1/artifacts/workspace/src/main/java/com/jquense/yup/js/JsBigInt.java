// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.math.BigInteger;

/** A JavaScript BigInt value. */
public final class JsBigInt {
  private final BigInteger value;

  public JsBigInt(BigInteger value) {
    this.value = value;
  }

  public BigInteger value() {
    return value;
  }

  @Override
  public String toString() {
    return value.toString(10) + "n";
  }
}
