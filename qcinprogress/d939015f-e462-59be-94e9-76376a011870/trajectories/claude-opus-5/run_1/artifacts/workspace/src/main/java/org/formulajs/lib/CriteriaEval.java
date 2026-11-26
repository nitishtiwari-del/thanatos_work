// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSException;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Undefined;

/** {@code utils/criteria-eval.js}: the small expression language of the criteria arguments. */
public final class CriteriaEval {
  public static final String TOKEN_TYPE_OPERATOR = "operator";
  public static final String TOKEN_TYPE_LITERAL = "literal";

  private static final String DEFAULT_OPERATOR = "=";
  private static final List<String> VALID_SYMBOLS = List.of(">", ">=", "<", "<=", "=", "<>");
  private static final List<String> SUPPORTED_TOKENS = List.of(TOKEN_TYPE_OPERATOR, TOKEN_TYPE_LITERAL);

  private CriteriaEval() {}

  /** A token of the criteria language. */
  public record Token(Object value, String type) {}

  public static Token createToken(Object value, String type) {
    if (!SUPPORTED_TOKENS.contains(type)) {
      throw JSException.error("Unsupported token type: " + type);
    }
    return new Token(value, type);
  }

  /** Numeric looking strings become numbers, as the original casts them. */
  private static Object castValueToCorrectType(Object value) {
    if (!(value instanceof String text)) {
      return value;
    }
    if (!isUnsignedDecimal(text)) {
      return text;
    }
    return text.indexOf('.') == -1
        ? Double.valueOf(JSNumber.parseInt(text, 10))
        : Double.valueOf(JSNumber.parseFloat(text));
  }

  /** The test of {@code /^\d+(\.\d+)?$/}. */
  private static boolean isUnsignedDecimal(String text) {
    int i = 0;
    int digits = 0;
    while (i < text.length() && isDigit(text.charAt(i))) {
      i++;
      digits++;
    }
    if (digits == 0) {
      return false;
    }
    if (i == text.length()) {
      return true;
    }
    if (text.charAt(i) != '.') {
      return false;
    }
    i++;
    int fraction = 0;
    while (i < text.length() && isDigit(text.charAt(i))) {
      i++;
      fraction++;
    }
    return fraction > 0 && i == text.length();
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static List<String> tokenizeExpression(String expression) {
    int expressionLength = expression.length();
    List<String> tokens = new ArrayList<>();
    int cursorIndex = 0;
    StringBuilder processedValue = new StringBuilder();
    StringBuilder processedSymbol = new StringBuilder();
    while (cursorIndex < expressionLength) {
      char c = expression.charAt(cursorIndex);
      switch (c) {
        case '>':
        case '<':
        case '=':
          processedSymbol.append(c);
          if (processedValue.length() > 0) {
            tokens.add(processedValue.toString());
            processedValue.setLength(0);
          }
          break;
        default:
          if (processedSymbol.length() > 0) {
            tokens.add(processedSymbol.toString());
            processedSymbol.setLength(0);
          }
          processedValue.append(c);
          break;
      }
      cursorIndex++;
    }
    if (processedValue.length() > 0) {
      tokens.add(processedValue.toString());
    }
    if (processedSymbol.length() > 0) {
      tokens.add(processedSymbol.toString());
    }
    return tokens;
  }

  private static JSArray analyzeTokens(List<String> tokens) {
    StringBuilder literalValue = new StringBuilder();
    JSArray analyzedTokens = JSArray.empty();
    for (int i = 0; i < tokens.size(); i++) {
      String token = tokens.get(i);
      if (i == 0 && VALID_SYMBOLS.contains(token)) {
        analyzedTokens.push(createToken(token, TOKEN_TYPE_OPERATOR));
      } else {
        literalValue.append(token);
      }
    }
    if (literalValue.length() > 0) {
      analyzedTokens.push(createToken(castValueToCorrectType(literalValue.toString()), TOKEN_TYPE_LITERAL));
    }
    if (analyzedTokens.length() > 0
        && !((Token) analyzedTokens.get(0)).type().equals(TOKEN_TYPE_OPERATOR)) {
      analyzedTokens.unshift(createToken(DEFAULT_OPERATOR, TOKEN_TYPE_OPERATOR));
    }
    return analyzedTokens;
  }

  public static JSArray parse(String expression) {
    return analyzeTokens(tokenizeExpression(expression));
  }

  /** Evaluates an expression given as an array of tokens. */
  public static boolean compute(JSArray tokens) {
    List<Object> values = new ArrayList<>();
    Object operator = Undefined.VALUE;
    for (Object element : tokens) {
      Token token = (Token) element;
      if (TOKEN_TYPE_OPERATOR.equals(token.type())) {
        operator = token.value();
      } else if (TOKEN_TYPE_LITERAL.equals(token.type())) {
        values.add(token.value());
      }
    }
    return evaluate(values, operator);
  }

  private static boolean evaluate(List<Object> values, Object operator) {
    Object left = values.size() > 0 ? values.get(0) : Undefined.VALUE;
    Object right = values.size() > 1 ? values.get(1) : Undefined.VALUE;
    if (!(operator instanceof String symbol)) {
      return false;
    }
    return switch (symbol) {
      case ">" -> JS.gt(left, right);
      case ">=" -> JS.ge(left, right);
      case "<" -> JS.lt(left, right);
      case "<=" -> JS.le(left, right);
      case "=" -> JS.looseEquals(left, right);
      case "<>" -> !JS.looseEquals(left, right);
      default -> false;
    };
  }
}
