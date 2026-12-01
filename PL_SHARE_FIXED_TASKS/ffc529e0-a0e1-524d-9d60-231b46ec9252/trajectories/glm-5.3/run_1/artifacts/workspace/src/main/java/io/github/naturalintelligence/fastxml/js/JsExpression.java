// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import io.github.naturalintelligence.fastxml.pathmatcher.Expression;

/** A path-expression-matcher expression, as the front end revives it from its options. */
public final class JsExpression extends JsHost {

  private final Expression expression;

  private JsExpression(Expression expression) {
    this.expression = expression;
  }

  /** Creates the value holding the given expression. */
  public static JsExpression of(Expression expression) {
    return new JsExpression(expression);
  }

  /** Returns the wrapped expression. */
  public Expression expression() {
    return expression;
  }

  /** Returns the pattern the expression was created from, as it converts to a string. */
  public String pattern() {
    return expression.pattern().toDisplayString();
  }

  @Override
  public String toDisplayString() {
    return expression.pattern().toDisplayString();
  }
}
