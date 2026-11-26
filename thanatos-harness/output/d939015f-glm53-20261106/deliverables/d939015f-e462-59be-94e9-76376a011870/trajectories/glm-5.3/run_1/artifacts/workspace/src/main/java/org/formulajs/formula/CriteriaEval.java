package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.Num;
import org.formulajs.js.JsException;

/**
 * The criteria expression evaluator of utils/criteria-eval.js: a tiny tokenizer and evaluator for
 * Excel criteria such as {@code ">=10"}.
 */
public final class CriteriaEval {
  private CriteriaEval() {}

  public static final String TOKEN_TYPE_OPERATOR = "operator";
  public static final String TOKEN_TYPE_LITERAL = "literal";

  /** A token of a criteria expression. */
  public static final class Token {
    public final Object value;
    public final String type;

    public Token(Object value, String type) {
      this.value = value;
      this.type = type;
    }
  }

  private static final String DEFAULT_OPERATOR = "=";
  private static final String[] VALID_SYMBOLS = {">", ">=", "<", "<=", "=", "<>"};

  /** createToken. */
  public static Token createToken(Object value, String type) {
    for (String supported : new String[] {TOKEN_TYPE_OPERATOR, TOKEN_TYPE_LITERAL}) {
      if (supported.equals(type)) {
        return new Token(value, type);
      }
    }
    throw JsException.error("Unsupported token type: " + type);
  }

  /** Tries to cast numeric values to their type passed as a string. */
  private static Object castValueToCorrectType(Object value) {
    if (!(value instanceof String)) {
      return value;
    }
    String s = (String) value;
    if (s.matches("^\\d+(\\.\\d+)?$")) {
      return s.indexOf('.') == -1 ? (Object) Double.valueOf(Num.parseInt(s, 10)) : (Object) Double.valueOf(Num.parseFloat(s));
    }
    return value;
  }

  /** Generate a stream of tokens from the passed expression. */
  private static List<String> tokenizeExpression(String expression) {
    int expressionLength = expression.length();
    List<String> tokens = new ArrayList<>();
    int cursorIndex = 0;
    StringBuilder processedValue = new StringBuilder();
    StringBuilder processedSymbol = new StringBuilder();

    while (cursorIndex < expressionLength) {
      String ch = expression.substring(cursorIndex, cursorIndex + 1);
      if (">".equals(ch) || "<".equals(ch) || "=".equals(ch)) {
        processedSymbol.append(ch);
        if (processedValue.length() > 0) {
          tokens.add(processedValue.toString());
          processedValue.setLength(0);
        }
      } else {
        if (processedSymbol.length() > 0) {
          tokens.add(processedSymbol.toString());
          processedSymbol.setLength(0);
        }
        processedValue.append(ch);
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

  /** Analyze and convert tokens to objects that describe their meaning. */
  private static List<Token> analyzeTokens(List<String> tokens) {
    StringBuilder literalValue = new StringBuilder();
    List<Token> analyzedTokens = new ArrayList<>();

    for (int i = 0; i < tokens.size(); i++) {
      String token = tokens.get(i);
      if (i == 0 && isValidSymbol(token)) {
        analyzedTokens.add(createToken(token, TOKEN_TYPE_OPERATOR));
      } else {
        literalValue.append(token);
      }
    }

    if (literalValue.length() > 0) {
      analyzedTokens.add(createToken(castValueToCorrectType(literalValue.toString()), TOKEN_TYPE_LITERAL));
    }

    if (!analyzedTokens.isEmpty() && !TOKEN_TYPE_OPERATOR.equals(analyzedTokens.get(0).type)) {
      analyzedTokens.add(0, createToken(DEFAULT_OPERATOR, TOKEN_TYPE_OPERATOR));
    }

    return analyzedTokens;
  }

  private static boolean isValidSymbol(String token) {
    for (String symbol : VALID_SYMBOLS) {
      if (symbol.equals(token)) {
        return true;
      }
    }
    return false;
  }

  /** Compute an expression passed as an array of tokens. */
  public static boolean compute(List<Token> tokens) {
    List<Object> values = new ArrayList<>();
    Object operator = null;

    for (Token token : tokens) {
      if (TOKEN_TYPE_OPERATOR.equals(token.type)) {
        operator = token.value;
      } else {
        values.add(token.value);
      }
    }

    return evaluate(values, operator);
  }

  /** Evaluate values based on the passed math operator, with JavaScript's loose comparisons. */
  private static boolean evaluate(List<Object> values, Object operator) {
    if (operator == null) {
      return false;
    }
    Object a = values.size() > 0 ? values.get(0) : null;
    Object b = values.size() > 1 ? values.get(1) : null;
    switch ((String) operator) {
      case ">":
        return Js.greaterThan(a, b);
      case ">=":
        return Js.greaterThanOrEqual(a, b);
      case "<":
        return Js.lessThan(a, b);
      case "<=":
        return Js.lessThanOrEqual(a, b);
      case "=":
        return Js.looseEquals(a, b);
      case "<>":
        return !Js.looseEquals(a, b);
      default:
        return false;
    }
  }

  /** parse. */
  public static List<Token> parse(String expression) {
    return analyzeTokens(tokenizeExpression(expression));
  }
}
