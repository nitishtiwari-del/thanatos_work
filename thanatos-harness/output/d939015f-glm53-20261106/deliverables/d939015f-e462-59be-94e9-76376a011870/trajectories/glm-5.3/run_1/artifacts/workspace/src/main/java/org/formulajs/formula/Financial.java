/*
  The financial functions of financial.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.formulajs.js.Js;
import org.formulajs.js.JsDate;
import org.formulajs.js.JsError;
import org.formulajs.js.Num;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/** The financial functions of financial.js. */
public final class Financial {
  private Financial() {}

  private static boolean validDate(Object d) {
    return d instanceof JsDate && !Double.isNaN(((JsDate) d).time);
  }

  private static JsDate ensureDate(Object d) {
    if (d instanceof JsDate) {
      return (JsDate) d;
    }
    return new JsDate(Js.toNumber(d));
  }

  /** The last coupon date before settlement. */
  private static JsDate lastCoupDateBeforeSettlement(JsDate settlement, Object maturity,
      double frequency) {
    Object dateValue = Common.parseDate(maturity);
    JsDate date = (JsDate) dateValue;
    date.setFullYear(settlement.getFullYear());
    if (Js.lessThan(date.time, settlement.time)) {
      date.setFullYear(Js.plus(date.getFullYear(), 1));
    }
    while (Js.greaterThan(date.time, settlement.time)) {
      date.setMonth(Js.plus(date.getMonth(), Js.divide(-12, frequency)));
    }
    return date;
  }

  private static Object validateFrequency(Object frequency) {
    Object parsed = Common.parseNumber(frequency);
    if (parsed instanceof JsError) {
      return parsed;
    }
    double value = asDouble(parsed);
    if (value != 1 && value != 2 && value != 4) {
      return Errors.NUM;
    }
    return value;
  }

  private static Object validateBasis(Object basis) {
    Object parsed = Common.parseNumber(basis);
    if (parsed instanceof JsError) {
      return parsed;
    }
    double value = asDouble(parsed);
    if (value != 0 && value != 1 && value != 2 && value != 3 && value != 4) {
      return Errors.NUM;
    }
    return value;
  }

  /** ACCRINT. */
  public static Object ACCRINT(Object[] args) {
    JsDate issue = ensureDate(arg(args, 0));
    JsDate firstInterest = ensureDate(arg(args, 1));
    JsDate settlement = ensureDate(arg(args, 2));
    Object rate = arg(args, 3);
    Object par = arg(args, 4);
    Object frequency = validateFrequency(arg(args, 5));
    Object basis = validateBasis(args.length > 6 ? args[6] : 0.0);
    if (Common.anyError(frequency, basis) != null) {
      return Errors.NUM;
    }
    if (!validDate(issue) || !validDate(firstInterest) || !validDate(settlement)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(rate, 0) || Js.lessThanOrEqual(par, 0)) {
      return Errors.NUM;
    }
    if (Js.lessThanOrEqual(settlement.time, issue.time)) {
      return Errors.NUM;
    }
    double parValue = Js.toBoolean(par) ? asDouble(par) : 0;
    double basisValue = Js.toBoolean(basis) ? asDouble(basis) : 0;
    return Js.times(
        Js.times(parValue, Js.toNumber(rate)),
        asDouble(DateTime.YEARFRAC(new Object[] {issue, settlement, basisValue})));
  }

  /** COUPDAYS. */
  public static Object COUPDAYS(Object[] args) {
    Object basis = validateBasis(args.length > 3 ? args[3] : Undefined.VALUE);
    Object frequency = validateFrequency(arg(args, 2));
    Object settlementValue = Common.parseDate(arg(args, 0));
    Object maturityValue = Common.parseDate(arg(args, 1));
    if (Common.anyError(settlementValue, maturityValue) != null) {
      return Errors.VALUE;
    }
    if (Common.anyError(frequency, basis) != null
        || Js.greaterThanOrEqual(
            ((JsDate) settlementValue).time, ((JsDate) maturityValue).time)) {
      return Errors.NUM;
    }
    if (Js.strictEquals(basis, 1.0)) {
      JsDate date =
          lastCoupDateBeforeSettlement((JsDate) settlementValue, maturityValue, asDouble(frequency));
      JsDate nextDate = date.copy();
      nextDate.setMonth(Js.plus(nextDate.getMonth(), Js.divide(12, asDouble(frequency))));
      return DateTime.DATEDIF(new Object[] {date, nextDate, "D"});
    }
    double numOfDays;
    switch (Js.toInt32(asDouble(basis))) {
      case 0:
      case 2:
      case 4:
        numOfDays = 360;
        break;
      case 3:
        numOfDays = 365;
        break;
      default:
        return Errors.NUM;
    }
    return Js.divide(numOfDays, asDouble(frequency));
  }

  /** CUMIPMT. */
  public static Object CUMIPMT(Object[] args) {
    Object rate = Common.parseNumber(arg(args, 0));
    Object nper = Common.parseNumber(arg(args, 1));
    Object pv = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(rate, nper, pv)) {
      return Errors.VALUE;
    }
    Object startPeriodValue = arg(args, 3);
    Object endPeriodValue = arg(args, 4);
    Object type = arg(args, 5);
    if (Js.lessThanOrEqual(rate, 0) || Js.lessThanOrEqual(nper, 0)
        || Js.lessThanOrEqual(pv, 0)) {
      return Errors.NUM;
    }
    if (Js.lessThan(startPeriodValue, 1) || Js.lessThan(endPeriodValue, 1)
        || Js.greaterThan(startPeriodValue, endPeriodValue)) {
      return Errors.NUM;
    }
    if (!Js.strictEquals(type, 0.0) && !Js.strictEquals(type, 1.0)) {
      return Errors.NUM;
    }
    double startPeriod = asDouble(startPeriodValue);
    double endPeriod = asDouble(endPeriodValue);
    double typeValue = asDouble(type);
    Object payment = PMT(new Object[] {rate, nper, pv, 0.0, type});
    double interest = 0;
    if (startPeriod == 1) {
      if (typeValue == 0) {
        interest = -asDouble(pv);
      }
      startPeriod = Js.plus(startPeriod, 1);
    }
    for (double i = startPeriod; Js.lessThanOrEqual(i, endPeriod); i = Js.plus(i, 1)) {
      interest =
          Js.plus(
              interest,
              typeValue == 1
                  ? Js.minus(
                      asDouble(FV(new Object[] {rate, Js.minus(i, 2), payment, pv, 1.0})),
                      asDouble(payment))
                  : asDouble(FV(new Object[] {rate, Js.minus(i, 1), payment, pv, 0.0})));
    }
    return Js.times(interest, asDouble(rate));
  }

  /** CUMPRINC. */
  public static Object CUMPRINC(Object[] args) {
    Object rate = Common.parseNumber(arg(args, 0));
    Object nper = Common.parseNumber(arg(args, 1));
    Object pv = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(rate, nper, pv)) {
      return Errors.VALUE;
    }
    Object startPeriodValue = arg(args, 3);
    Object endValue = arg(args, 4);
    Object type = arg(args, 5);
    if (Js.lessThanOrEqual(rate, 0) || Js.lessThanOrEqual(nper, 0)
        || Js.lessThanOrEqual(pv, 0)) {
      return Errors.NUM;
    }
    if (Js.lessThan(startPeriodValue, 1) || Js.lessThan(endValue, 1)
        || Js.greaterThan(startPeriodValue, endValue)) {
      return Errors.NUM;
    }
    if (!Js.strictEquals(type, 0.0) && !Js.strictEquals(type, 1.0)) {
      return Errors.NUM;
    }
    double startPeriod = asDouble(startPeriodValue);
    double end = asDouble(endValue);
    double typeValue = asDouble(type);
    Object payment = PMT(new Object[] {rate, nper, pv, 0.0, type});
    double principal = 0;
    if (startPeriod == 1) {
      principal =
          typeValue == 0
              ? Js.plus(asDouble(payment), Js.times(asDouble(pv), asDouble(rate)))
              : asDouble(payment);
      startPeriod = Js.plus(startPeriod, 1);
    }
    for (double i = startPeriod; Js.lessThanOrEqual(i, end); i = Js.plus(i, 1)) {
      principal =
          Js.plus(
              principal,
              typeValue > 0
                  ? Js.minus(
                      asDouble(payment),
                      Js.times(
                          Js.minus(
                              asDouble(FV(new Object[] {rate, Js.minus(i, 2), payment, pv, 1.0})),
                              asDouble(payment)),
                          asDouble(rate)))
                  : Js.minus(
                      asDouble(payment),
                      Js.times(
                          asDouble(FV(new Object[] {rate, Js.minus(i, 1), payment, pv, 0.0})),
                          asDouble(rate))));
    }
    return principal;
  }

  /** DB. */
  public static Object DB(Object[] args) {
    Object monthValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object month = monthValue instanceof Undefined ? 12.0 : Common.parseNumber(monthValue);
    Object cost = Common.parseNumber(arg(args, 0));
    Object salvage = Common.parseNumber(arg(args, 1));
    Object life = Common.parseNumber(arg(args, 2));
    Object period = Common.parseNumber(arg(args, 3));
    if (Common.anyIsError(cost, salvage, life, period, month)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(cost, 0) || Js.lessThan(salvage, 0) || Js.lessThan(life, 0)
        || Js.lessThan(period, 0)) {
      return Errors.NUM;
    }
    double monthValue2 = asDouble(month);
    if (!(monthValue2 >= 1 && monthValue2 <= 12 && monthValue2 == Math.floor(monthValue2))) {
      return Errors.NUM;
    }
    if (Js.greaterThan(period, life)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(salvage, cost)) {
      return 0.0;
    }
    // (1 - V8Math.pow(salvage / cost, 1 / life)).toFixed(3)
    double rate =
        Js.toNumber(Num.toFixed(
            Js.minus(1, V8Math.pow(Js.divide(asDouble(salvage), asDouble(cost)),
                Js.divide(1, asDouble(life)))), 3));
    double initial = Js.divide(Js.times(Js.times(asDouble(cost), rate), monthValue2), 12);
    double total = initial;
    double current = 0;
    double ceiling =
        Js.strictEquals(period, life) ? Js.minus(asDouble(life), 1) : asDouble(period);
    for (double i = 2; Js.lessThanOrEqual(i, ceiling); i = Js.plus(i, 1)) {
      current = Js.times(Js.minus(asDouble(cost), total), rate);
      total = Js.plus(total, current);
    }
    if (Js.strictEquals(period, 1.0)) {
      return initial;
    }
    if (Js.strictEquals(period, life)) {
      return Js.times(Js.minus(asDouble(cost), total), rate);
    }
    return current;
  }

  /** DDB. */
  public static Object DDB(Object[] args) {
    Object factorValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object factor = factorValue instanceof Undefined ? 2.0 : Common.parseNumber(factorValue);
    Object cost = Common.parseNumber(arg(args, 0));
    Object salvage = Common.parseNumber(arg(args, 1));
    Object life = Common.parseNumber(arg(args, 2));
    Object period = Common.parseNumber(arg(args, 3));
    if (Common.anyIsError(cost, salvage, life, period, factor)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(cost, 0) || Js.lessThan(salvage, 0) || Js.lessThan(life, 0)
        || Js.lessThan(period, 0) || Js.lessThanOrEqual(factor, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThan(period, life)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(salvage, cost)) {
      return 0.0;
    }
    double total = 0;
    double current = 0;
    for (double i = 1; Js.lessThanOrEqual(i, asDouble(period)); i = Js.plus(i, 1)) {
      current =
          Js.min(
              Js.times(Js.minus(asDouble(cost), total), Js.divide(asDouble(factor), asDouble(life))),
              Js.minus(Js.minus(asDouble(cost), asDouble(salvage)), total));
      total = Js.plus(total, current);
    }
    return current;
  }

  /** The day count basis of DISC and PRICEDISC. */
  private static double[] basisDiff(JsDate settlement, JsDate maturity, double basis) {
    double basisVal;
    Object diff;
    if (basis == 0) {
      basisVal = 360;
      diff = DateTime.DAYS360(new Object[] {settlement, maturity, Boolean.FALSE});
    } else if (basis == 1) {
      basisVal = 365;
      diff = DateTime.DATEDIF(new Object[] {settlement, maturity, "D"});
    } else if (basis == 2) {
      basisVal = 360;
      diff = DateTime.DATEDIF(new Object[] {settlement, maturity, "D"});
    } else if (basis == 3) {
      basisVal = 365;
      diff = DateTime.DATEDIF(new Object[] {settlement, maturity, "D"});
    } else if (basis == 4) {
      basisVal = 360;
      diff = DateTime.DAYS360(new Object[] {settlement, maturity, Boolean.TRUE});
    } else {
      return null;
    }
    return new double[] {basisVal, Js.toNumber(diff)};
  }

  /** DISC. */
  public static Object DISC(Object[] args) {
    Object settlement = Common.parseDate(arg(args, 0));
    Object maturity = Common.parseDate(arg(args, 1));
    Object pr = Common.parseNumber(arg(args, 2));
    Object redemption = Common.parseNumber(arg(args, 3));
    Object basisValue = Common.parseNumber(args.length > 4 ? args[4] : Undefined.VALUE);
    Object basis = Js.toBoolean(basisValue) ? basisValue : 0.0;
    if (Common.anyIsError(settlement, maturity, pr, redemption, basis)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(pr, 0) || Js.lessThanOrEqual(redemption, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(((JsDate) settlement).time, ((JsDate) maturity).time)) {
      return Errors.VALUE;
    }
    double[] values = basisDiff((JsDate) settlement, (JsDate) maturity, asDouble(basis));
    if (values == null) {
      return Errors.NUM;
    }
    return Js.divide(
        Js.times(
            Js.divide(Js.minus(asDouble(redemption), asDouble(pr)), asDouble(redemption)),
            values[0]),
        values[1]);
  }

  /** DOLLARDE. */
  public static Object DOLLARDE(Object[] args) {
    Object fractionalDollar = Common.parseNumber(arg(args, 0));
    Object fraction = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(fractionalDollar, fraction)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(fraction, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(fraction, 0) && Js.lessThan(fraction, 1)) {
      return Errors.DIV0;
    }
    double fractionValue = Num.parseInt(Js.toString(asDouble(fraction)), 10);
    double result = Num.parseInt(Js.toString(asDouble(fractionalDollar)), 10);
    result =
        Js.plus(
            result,
            Js.divide(
                Js.times(
                    Js.mod(asDouble(fractionalDollar), 1),
                    V8Math.pow(10, Math.ceil(V8Math.log(fractionValue) / V8Math.log(10)))),
                fractionValue));
    double power = V8Math.pow(10, Js.plus(Math.ceil(V8Math.log(fractionValue) / V8Math.log(2)), 1));
    return Js.divide(Js.round(Js.times(result, power)), power);
  }

  /** DOLLARFR. */
  public static Object DOLLARFR(Object[] args) {
    Object decimalDollar = Common.parseNumber(arg(args, 0));
    Object fraction = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(decimalDollar, fraction)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(fraction, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(fraction, 0) && Js.lessThan(fraction, 1)) {
      return Errors.DIV0;
    }
    double fractionValue = Num.parseInt(Js.toString(asDouble(fraction)), 10);
    double result = Num.parseInt(Js.toString(asDouble(decimalDollar)), 10);
    return Js.plus(
        result,
        Js.times(
            Js.times(Js.mod(asDouble(decimalDollar), 1),
                V8Math.pow(10, -Math.ceil(V8Math.log(fractionValue) / V8Math.log(10)))),
            fractionValue));
  }

  /** EFFECT. */
  public static Object EFFECT(Object[] args) {
    Object nominalRate = Common.parseNumber(arg(args, 0));
    Object npery = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(nominalRate, npery)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(nominalRate, 0) || Js.lessThan(npery, 1)) {
      return Errors.NUM;
    }
    double nperyValue = Num.parseInt(Js.toString(asDouble(npery)), 10);
    return Js.minus(V8Math.pow(Js.plus(1, Js.divide(asDouble(nominalRate), nperyValue)),
        nperyValue), 1);
  }

  /** FV. */
  public static Object FV(Object[] args) {
    Object valueValue = args.length > 3 ? args[3] : Undefined.VALUE;
    Object typeValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object value = Js.toBoolean(valueValue) ? valueValue : 0.0;
    Object type = Js.toBoolean(typeValue) ? typeValue : 0.0;
    Object rate = Common.parseNumber(arg(args, 0));
    Object nper = Common.parseNumber(arg(args, 1));
    Object payment = Common.parseNumber(arg(args, 2));
    value = Common.parseNumber(value);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, nper, payment, value, type)) {
      return Errors.VALUE;
    }
    double result;
    if (Js.strictEquals(rate, 0.0)) {
      result = Js.plus(asDouble(value), Js.times(asDouble(payment), asDouble(nper)));
    } else {
      double term = V8Math.pow(Js.plus(1, asDouble(rate)), asDouble(nper));
      if (Js.strictEquals(type, 1.0)) {
        result =
            Js.plus(
                Js.times(asDouble(value), term),
                Js.divide(
                    Js.times(Js.times(asDouble(payment), Js.plus(1, asDouble(rate))),
                        Js.minus(term, 1)),
                    asDouble(rate)));
      } else {
        result =
            Js.plus(
                Js.times(asDouble(value), term),
                Js.divide(Js.times(asDouble(payment), Js.minus(term, 1)), asDouble(rate)));
      }
    }
    return -result;
  }

  /** FVSCHEDULE. */
  public static Object FVSCHEDULE(Object[] args) {
    Object principal = Common.parseNumber(arg(args, 0));
    Object schedule = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(principal, schedule)) {
      return Errors.VALUE;
    }
    List<Object> rates = (List<Object>) schedule;
    double future = asDouble(principal);
    for (Object rate : rates) {
      future = Js.times(future, Js.plus(1, Js.toNumber(rate)));
    }
    return future;
  }

  /** IPMT. */
  public static Object IPMT(Object[] args) {
    Object fvValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object typeValue = args.length > 5 ? args[5] : Undefined.VALUE;
    Object fv = Js.toBoolean(fvValue) ? fvValue : 0.0;
    Object type = Js.toBoolean(typeValue) ? typeValue : 0.0;
    Object rate = Common.parseNumber(arg(args, 0));
    Object per = Common.parseNumber(arg(args, 1));
    Object nper = Common.parseNumber(arg(args, 2));
    Object pv = Common.parseNumber(arg(args, 3));
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, per, nper, pv, fv, type)) {
      return Errors.VALUE;
    }
    Object payment = PMT(new Object[] {rate, nper, pv, fv, type});
    double interest;
    if (Js.strictEquals(per, 1.0)) {
      interest = Js.strictEquals(type, 1.0) ? 0 : -asDouble(pv);
    } else if (Js.strictEquals(type, 1.0)) {
      interest =
          Js.minus(
              asDouble(FV(new Object[] {rate, Js.minus(asDouble(per), 2), payment, pv, 1.0})),
              asDouble(payment));
    } else {
      interest =
          asDouble(FV(new Object[] {rate, Js.minus(asDouble(per), 1), payment, pv, 0.0}));
    }
    return Js.times(interest, asDouble(rate));
  }

  /** IRR. */
  public static Object IRR(Object[] args) {
    Object guessValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object guess;
    if (Js.isNumber(guessValue)) {
      guess = guessValue;
    } else if (guessValue instanceof Undefined) {
      guess = 0.1;
    } else {
      guess = Common.parseNumber(guessValue);
    }
    List<Object> flatValues = Common.flatten(new Object[] {arg(args, 0)});
    List<Object> defined = new ArrayList<>();
    for (Object value : flatValues) {
      if (Common.isDefined(value)) {
        defined.add(value);
      }
    }
    Object values = Common.parseNumberArray(defined);
    if (Common.anyIsError(values, guess)) {
      return Errors.VALUE;
    }
    List<Object> cashFlowValues = (List<Object>) values;
    double[] cashFlows = new double[cashFlowValues.size()];
    boolean positive = false;
    boolean negative = false;
    for (int i = 0; i < cashFlowValues.size(); i++) {
      cashFlows[i] = asDouble(cashFlowValues.get(i));
      if (cashFlows[i] > 0) {
        positive = true;
      }
      if (cashFlows[i] < 0) {
        negative = true;
      }
    }
    if (!positive || !negative) {
      return Errors.NUM;
    }
    double guessValue2 = asDouble(guess);
    double epsMax = 1e-10;
    int maxIterations = 1000;
    Map<Double, Double> npvCache = new LinkedHashMap<>();
    double rate = guessValue2;
    double prevRate = rate;
    int iteration = 0;
    while (iteration < maxIterations) {
      double currentNpv = cachedNpv(npvCache, cashFlows, rate);
      if (Js.abs(currentNpv) < epsMax) {
        return rate;
      }
      if (iteration > 0 && Js.abs(Js.minus(rate, prevRate)) < epsMax * 10) {
        break;
      }
      double delta = Js.max(0.0001, Js.abs(Js.times(rate, 0.0001)));
      double derivNpv = Js.divide(
          Js.minus(cachedNpv(npvCache, cashFlows, Js.plus(rate, delta)), currentNpv), delta);
      if (Js.abs(derivNpv) < epsMax) {
        break;
      }
      prevRate = rate;
      double newtonStep = Js.divide(currentNpv, derivNpv);
      double maxStep = Js.max(0.1, Js.abs(Js.times(rate, 0.5)));
      if (Js.abs(newtonStep) > maxStep) {
        rate = Js.minus(rate, Js.times(Js.sign(newtonStep), maxStep));
      } else {
        rate = Js.minus(rate, newtonStep);
      }
      if (rate <= -1) {
        rate = -0.99999999;
      }
      if (rate > 1000) {
        rate = 1000;
      }
      iteration++;
    }
    double npvAtRate = cachedNpv(npvCache, cashFlows, rate);
    if (Js.abs(npvAtRate) < epsMax) {
      return rate;
    }
    double a;
    double b;
    if (npvAtRate > 0) {
      a = rate;
      b = Js.plus(rate, 0.1);
      while (cachedNpv(npvCache, cashFlows, b) > 0 && b < 1000) {
        b = Js.plus(Js.times(b, 2), 0.1);
      }
      if (b >= 1000) {
        return rate;
      }
    } else {
      b = rate;
      a = Js.max(-0.99999999, Js.minus(rate, 0.1));
      while (cachedNpv(npvCache, cashFlows, a) < 0 && a > -0.99999999) {
        a = Js.max(-0.99999999, Js.minus(a, 0.1));
      }
      if (a <= -0.99999999) {
        return rate;
      }
    }
    double c = 0;
    for (int i = 0; i < maxIterations; i++) {
      c = Js.divide(Js.plus(a, b), 2);
      double npvC = cachedNpv(npvCache, cashFlows, c);
      if (Js.abs(npvC) < epsMax || Js.abs(Js.minus(b, a)) < epsMax) {
        return c;
      }
      if (Js.times(npvC, cachedNpv(npvCache, cashFlows, a)) < 0) {
        b = c;
      } else {
        a = c;
      }
    }
    return c;
  }

  /** The NPV of IRR, with the memoization the reference has. */
  private static double cachedNpv(Map<Double, Double> cache, double[] cashFlows, double rate) {
    double roundedRate = Js.divide(Js.round(Js.times(rate, 1e10)), 1e10);
    Double cached = cache.get(roundedRate);
    if (cached != null) {
      return cached;
    }
    double result = cashFlows[0];
    double r = Js.plus(1, roundedRate);
    double factor = 1;
    for (int i = 1; i < cashFlows.length; i++) {
      factor = Js.times(factor, r);
      result = Js.plus(result, Js.divide(cashFlows[i], factor));
    }
    cache.put(roundedRate, result);
    return result;
  }

  /** ISPMT. */
  public static Object ISPMT(Object[] args) {
    Object rate = Common.parseNumber(arg(args, 0));
    Object per = Common.parseNumber(arg(args, 1));
    Object nper = Common.parseNumber(arg(args, 2));
    Object pv = Common.parseNumber(arg(args, 3));
    if (Common.anyIsError(rate, per, nper, pv)) {
      return Errors.VALUE;
    }
    return Js.times(
        Js.times(asDouble(pv), asDouble(rate)),
        Js.minus(Js.divide(asDouble(per), asDouble(nper)), 1));
  }

  /** MIRR. */
  public static Object MIRR(Object[] args) {
    Object values = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object financeRate = Common.parseNumber(arg(args, 1));
    Object reinvestRate = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(values, financeRate, reinvestRate)) {
      return Errors.VALUE;
    }
    List<Object> allValues = (List<Object>) values;
    int n = allValues.size();
    List<Object> payments = new ArrayList<>();
    List<Object> incomes = new ArrayList<>();
    for (Object value : allValues) {
      if (Js.lessThan(value, 0)) {
        payments.add(value);
      } else {
        incomes.add(value);
      }
    }
    double num =
        Js.times(
            -asDouble(NPV(new Object[] {reinvestRate, incomes})),
            V8Math.pow(Js.plus(1, asDouble(reinvestRate)), n - 1));
    double den =
        Js.times(asDouble(NPV(new Object[] {financeRate, payments})),
            Js.plus(1, asDouble(financeRate)));
    return Js.minus(V8Math.pow(Js.divide(num, den), Js.divide(1, n - 1)), 1);
  }

  /** NOMINAL. */
  public static Object NOMINAL(Object[] args) {
    Object effectRate = Common.parseNumber(arg(args, 0));
    Object npery = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(effectRate, npery)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(effectRate, 0) || Js.lessThan(npery, 1)) {
      return Errors.NUM;
    }
    double nperyValue = Num.parseInt(Js.toString(asDouble(npery)), 10);
    return Js.times(
        Js.minus(
            V8Math.pow(Js.plus(asDouble(effectRate), 1), Js.divide(1, nperyValue)),
            1),
        nperyValue);
  }

  /** NPER. */
  public static Object NPER(Object[] args) {
    Object typeValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object fvValue = args.length > 3 ? args[3] : Undefined.VALUE;
    Object type = typeValue instanceof Undefined ? 0.0 : typeValue;
    Object fv = fvValue instanceof Undefined ? 0.0 : fvValue;
    Object rate = Common.parseNumber(arg(args, 0));
    Object pmt = Common.parseNumber(arg(args, 1));
    Object pv = Common.parseNumber(arg(args, 2));
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, pmt, pv, fv, type)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(rate, 0.0)) {
      return Js.divide(-Js.plus(asDouble(pv), asDouble(fv)), asDouble(pmt));
    }
    double num =
        Js.minus(
            Js.times(asDouble(pmt), Js.plus(1, Js.times(asDouble(rate), asDouble(type)))),
            Js.times(asDouble(fv), asDouble(rate)));
    double den =
        Js.plus(
            Js.times(asDouble(pv), asDouble(rate)),
            Js.times(asDouble(pmt), Js.plus(1, Js.times(asDouble(rate), asDouble(type)))));
    return Js.divide(V8Math.log(Js.divide(num, den)), V8Math.log(Js.plus(1, asDouble(rate))));
  }

  /** NPV. */
  public static Object NPV(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> values = (List<Object>) parsed;
    double rate = asDouble(Js.element(values, 0));
    double value = 0;
    for (int j = 1; j < values.size(); j++) {
      value = Js.plus(value, Js.divide(asDouble(values.get(j)),
          V8Math.pow(Js.plus(1, rate), j)));
    }
    return value;
  }

  /** PDURATION. */
  public static Object PDURATION(Object[] args) {
    Object rate = Common.parseNumber(arg(args, 0));
    Object pv = Common.parseNumber(arg(args, 1));
    Object fv = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(rate, pv, fv)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(rate, 0)) {
      return Errors.NUM;
    }
    return Js.divide(
        Js.minus(V8Math.log(asDouble(fv)), V8Math.log(asDouble(pv))),
        V8Math.log(Js.plus(1, asDouble(rate))));
  }

  /** PMT. */
  public static Object PMT(Object[] args) {
    Object fvValue = args.length > 3 ? args[3] : Undefined.VALUE;
    Object typeValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object fv = Js.toBoolean(fvValue) ? fvValue : 0.0;
    Object type = Js.toBoolean(typeValue) ? typeValue : 0.0;
    Object rate = Common.parseNumber(arg(args, 0));
    Object nper = Common.parseNumber(arg(args, 1));
    Object pv = Common.parseNumber(arg(args, 2));
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, nper, pv, fv, type)) {
      return Errors.VALUE;
    }
    double result;
    if (Js.strictEquals(rate, 0.0)) {
      result = Js.divide(Js.plus(asDouble(pv), asDouble(fv)), asDouble(nper));
    } else {
      double term = V8Math.pow(Js.plus(1, asDouble(rate)), asDouble(nper));
      if (Js.strictEquals(type, 1.0)) {
        result =
            Js.divide(
                Js.plus(
                    Js.divide(Js.times(asDouble(fv), asDouble(rate)), Js.minus(term, 1)),
                    Js.divide(
                        Js.times(asDouble(pv), asDouble(rate)),
                        Js.minus(1, Js.divide(1, term)))),
                Js.plus(1, asDouble(rate)));
      } else {
        result =
            Js.plus(
                Js.divide(Js.times(asDouble(fv), asDouble(rate)), Js.minus(term, 1)),
                Js.divide(
                    Js.times(asDouble(pv), asDouble(rate)),
                    Js.minus(1, Js.divide(1, term))));
      }
    }
    return -result;
  }

  /** PPMT. */
  public static Object PPMT(Object[] args) {
    Object fvValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object typeValue = args.length > 5 ? args[5] : Undefined.VALUE;
    Object fv = Js.toBoolean(fvValue) ? fvValue : 0.0;
    Object type = Js.toBoolean(typeValue) ? typeValue : 0.0;
    Object rate = Common.parseNumber(arg(args, 0));
    Object nper = Common.parseNumber(arg(args, 2));
    Object pv = Common.parseNumber(arg(args, 3));
    Object per = arg(args, 1);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, nper, pv, fv, type)) {
      return Errors.VALUE;
    }
    return Js.minus(
        asDouble(PMT(new Object[] {rate, nper, pv, fv, type})),
        asDouble(IPMT(new Object[] {rate, per, nper, pv, fv, type})));
  }

  /** PRICEDISC. */
  public static Object PRICEDISC(Object[] args) {
    Object settlement = Common.parseDate(arg(args, 0));
    Object maturity = Common.parseDate(arg(args, 1));
    Object discount = Common.parseNumber(arg(args, 2));
    Object redemption = Common.parseNumber(arg(args, 3));
    Object basisValue = Common.parseNumber(args.length > 4 ? args[4] : Undefined.VALUE);
    Object basis = Js.toBoolean(basisValue) ? basisValue : 0.0;
    if (Common.anyIsError(settlement, maturity, discount, redemption, basis)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(discount, 0) || Js.lessThanOrEqual(redemption, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(((JsDate) settlement).time, ((JsDate) maturity).time)) {
      return Errors.VALUE;
    }
    double[] values = basisDiff((JsDate) settlement, (JsDate) maturity, asDouble(basis));
    if (values == null) {
      return Errors.NUM;
    }
    return Js.minus(
        asDouble(redemption),
        Js.divide(Js.times(Js.times(asDouble(discount), asDouble(redemption)), values[1]),
            values[0]));
  }

  /** PV. */
  public static Object PV(Object[] args) {
    Object fvValue = args.length > 3 ? args[3] : Undefined.VALUE;
    Object typeValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object fv = Js.toBoolean(fvValue) ? fvValue : 0.0;
    Object type = Js.toBoolean(typeValue) ? typeValue : 0.0;
    Object rate = Common.parseNumber(arg(args, 0));
    Object per = Common.parseNumber(arg(args, 1));
    Object pmt = Common.parseNumber(arg(args, 2));
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, per, pmt, fv, type)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(rate, 0.0)) {
      return -Js.plus(Js.times(asDouble(pmt), asDouble(per)), asDouble(fv));
    }
    return Js.divide(
        Js.minus(
            Js.times(
                Js.times(
                    Js.divide(Js.minus(1, V8Math.pow(Js.plus(1, asDouble(rate)), asDouble(per))),
                        asDouble(rate)),
                    asDouble(pmt)),
                Js.plus(1, Js.times(asDouble(rate), asDouble(type)))),
            asDouble(fv)),
        V8Math.pow(Js.plus(1, asDouble(rate)), asDouble(per)));
  }

  /** RATE. */
  public static Object RATE(Object[] args) {
    Object guessValue = args.length > 5 ? args[5] : Undefined.VALUE;
    Object guess = guessValue instanceof Undefined ? 0.1 : guessValue;
    Object fvValue = args.length > 3 ? args[3] : Undefined.VALUE;
    Object typeValue = args.length > 4 ? args[4] : Undefined.VALUE;
    Object fv = fvValue instanceof Undefined ? 0.0 : fvValue;
    Object type = typeValue instanceof Undefined ? 0.0 : typeValue;
    Object nper = Common.parseNumber(arg(args, 0));
    Object pmt = Common.parseNumber(arg(args, 1));
    Object pv = Common.parseNumber(arg(args, 2));
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    guess = Common.parseNumber(guess);
    if (Common.anyIsError(nper, pmt, pv, fv, type, guess)) {
      return Errors.VALUE;
    }
    double epsMax = 1e-10;
    int iterMax = 100;
    double rate = asDouble(guess);
    double typeValue2 = Js.toBoolean(type) ? 1 : 0;
    for (int i = 0; i < iterMax; i++) {
      if (rate <= -1) {
        return Errors.NUM;
      }
      double y;
      double f;
      if (Js.abs(rate) < epsMax) {
        y =
            Js.plus(
                Js.plus(
                    Js.times(asDouble(pv), Js.plus(1, Js.times(asDouble(nper), rate))),
                    Js.times(Js.times(asDouble(pmt), Js.plus(1, Js.times(rate, typeValue2))),
                        asDouble(nper))),
                asDouble(fv));
      } else {
        f = V8Math.pow(Js.plus(1, rate), asDouble(nper));
        y =
            Js.plus(
                Js.plus(Js.times(asDouble(pv), f),
                    Js.times(Js.times(asDouble(pmt), Js.plus(Js.divide(1, rate), typeValue2)),
                        Js.minus(f, 1))),
                asDouble(fv));
      }
      if (Js.abs(y) < epsMax) {
        return rate;
      }
      double dy;
      if (Js.abs(rate) < epsMax) {
        dy =
            Js.plus(
                Js.times(asDouble(pv), asDouble(nper)),
                Js.times(Js.times(asDouble(pmt), typeValue2), asDouble(nper)));
      } else {
        f = V8Math.pow(Js.plus(1, rate), asDouble(nper));
        double df = Js.times(asDouble(nper), V8Math.pow(Js.plus(1, rate),
            Js.minus(asDouble(nper), 1)));
        dy =
            Js.plus(
                Js.plus(
                    Js.times(asDouble(pv), df),
                    Js.times(Js.times(asDouble(pmt), Js.plus(Js.divide(1, rate), typeValue2)),
                        df)),
                Js.times(
                    Js.times(asDouble(pmt), -Js.divide(1, Js.times(rate, rate))),
                    Js.minus(f, 1)));
      }
      rate = Js.minus(rate, Js.divide(y, dy));
    }
    return rate;
  }

  /** RRI. */
  public static Object RRI(Object[] args) {
    Object nper = Common.parseNumber(arg(args, 0));
    Object pv = Common.parseNumber(arg(args, 1));
    Object fv = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(nper, pv, fv)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(nper, 0.0) || Js.strictEquals(pv, 0.0)) {
      return Errors.NUM;
    }
    return Js.minus(
        V8Math.pow(Js.divide(asDouble(fv), asDouble(pv)), Js.divide(1, asDouble(nper))), 1);
  }

  /** SLN. */
  public static Object SLN(Object[] args) {
    Object cost = Common.parseNumber(arg(args, 0));
    Object salvage = Common.parseNumber(arg(args, 1));
    Object life = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(cost, salvage, life)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(life, 0.0)) {
      return Errors.NUM;
    }
    return Js.divide(Js.minus(asDouble(cost), asDouble(salvage)), asDouble(life));
  }

  /** SYD. */
  public static Object SYD(Object[] args) {
    Object cost = Common.parseNumber(arg(args, 0));
    Object salvage = Common.parseNumber(arg(args, 1));
    Object life = Common.parseNumber(arg(args, 2));
    Object per = Common.parseNumber(arg(args, 3));
    if (Common.anyIsError(cost, salvage, life, per)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(life, 0.0)) {
      return Errors.NUM;
    }
    if (Js.lessThan(per, 1) || Js.greaterThan(per, life)) {
      return Errors.NUM;
    }
    double perValue = Num.parseInt(Js.toString(asDouble(per)), 10);
    return Js.divide(
        Js.times(
            Js.times(Js.minus(asDouble(cost), asDouble(salvage)),
                Js.plus(Js.minus(asDouble(life), perValue), 1)),
            2),
        Js.times(asDouble(life), Js.plus(asDouble(life), 1)));
  }

  /** TBILLEQ. */
  public static Object TBILLEQ(Object[] args) {
    Object settlement = Common.parseDate(arg(args, 0));
    Object maturity = Common.parseDate(arg(args, 1));
    Object discount = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(settlement, maturity, discount)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(discount, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThan(((JsDate) settlement).time, ((JsDate) maturity).time)) {
      return Errors.NUM;
    }
    if (Js.minus(((JsDate) maturity).time, ((JsDate) settlement).time)
        > 365 * 24 * 60 * 60 * 1000.0) {
      return Errors.NUM;
    }
    return Js.divide(
        Js.times(365, asDouble(discount)),
        Js.minus(
            360,
            Js.times(asDouble(discount),
                asDouble(DateTime.DAYS360(
                    new Object[] {settlement, maturity, Boolean.FALSE})))));
  }

  /** TBILLPRICE. */
  public static Object TBILLPRICE(Object[] args) {
    Object settlement = Common.parseDate(arg(args, 0));
    Object maturity = Common.parseDate(arg(args, 1));
    Object discount = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(settlement, maturity, discount)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(discount, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThan(((JsDate) settlement).time, ((JsDate) maturity).time)) {
      return Errors.NUM;
    }
    if (Js.minus(((JsDate) maturity).time, ((JsDate) settlement).time)
        > 365 * 24 * 60 * 60 * 1000.0) {
      return Errors.NUM;
    }
    return Js.times(
        100,
        Js.minus(
            1,
            Js.divide(
                Js.times(
                    asDouble(discount),
                    asDouble(DateTime.DAYS360(
                        new Object[] {settlement, maturity, Boolean.FALSE}))),
                360)));
  }

  /** TBILLYIELD. */
  public static Object TBILLYIELD(Object[] args) {
    Object settlement = Common.parseDate(arg(args, 0));
    Object maturity = Common.parseDate(arg(args, 1));
    Object pr = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(settlement, maturity, pr)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(pr, 0)) {
      return Errors.NUM;
    }
    if (Js.greaterThan(((JsDate) settlement).time, ((JsDate) maturity).time)) {
      return Errors.NUM;
    }
    if (Js.minus(((JsDate) maturity).time, ((JsDate) settlement).time)
        > 365 * 24 * 60 * 60 * 1000.0) {
      return Errors.NUM;
    }
    return Js.divide(
        Js.times(Js.minus(100, asDouble(pr)), 360),
        Js.times(
            asDouble(pr),
            asDouble(DateTime.DAYS360(new Object[] {settlement, maturity, Boolean.FALSE}))));
  }

  /** XIRR. */
  public static Object XIRR(Object[] args) {
    Object values = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object dates = Common.parseDateArray(Common.flatten(new Object[] {arg(args, 1)}));
    Object guess = Common.parseNumber(args.length > 2 ? args[2] : Undefined.VALUE);
    if (Common.anyIsError(values, dates, guess)) {
      return Errors.VALUE;
    }
    List<Object> cashFlows = (List<Object>) values;
    List<Object> dateList = (List<Object>) dates;
    boolean positive = false;
    boolean negative = false;
    for (Object value : cashFlows) {
      if (Js.greaterThan(value, 0)) {
        positive = true;
      }
      if (Js.lessThan(value, 0)) {
        negative = true;
      }
    }
    if (!positive || !negative) {
      return Errors.NUM;
    }
    double guessValue = Js.toBoolean(guess) ? asDouble(guess) : 0.1;
    double resultRate = guessValue;
    double epsMax = 1e-10;
    double newRate;
    double epsRate;
    double resultValue;
    do {
      resultValue = xirrResult(cashFlows, dateList, resultRate);
      newRate =
          Js.minus(resultValue, Js.divide(resultValue,
              xirrResultDeriv(cashFlows, dateList, resultRate)));
      epsRate = Js.abs(Js.minus(newRate, resultRate));
      resultRate = newRate;
    } while (epsRate > epsMax && Js.abs(resultValue) > epsMax);
    return resultRate;
  }

  private static double xirrResult(List<Object> values, List<Object> dates, double rate) {
    double r = Js.plus(rate, 1);
    double result = asDouble(Js.element(values, 0));
    for (int i = 1; i < values.size(); i++) {
      result =
          Js.plus(
              result,
              Js.divide(
                  asDouble(values.get(i)),
                  V8Math.pow(
                      r,
                      Js.divide(
                          asDouble(DateTime.DAYS(
                              new Object[] {dates.get(i), dates.get(0)})),
                          365))));
    }
    return result;
  }

  private static double xirrResultDeriv(List<Object> values, List<Object> dates, double rate) {
    double r = Js.plus(rate, 1);
    double result = 0;
    for (int i = 1; i < values.size(); i++) {
      double frac =
          Js.divide(asDouble(DateTime.DAYS(new Object[] {dates.get(i), dates.get(0)})), 365);
      result =
          Js.minus(result, Js.divide(Js.times(frac, asDouble(values.get(i))),
              V8Math.pow(r, Js.plus(frac, 1))));
    }
    return result;
  }

  /** XNPV. */
  public static Object XNPV(Object[] args) {
    Object rate = Common.parseNumber(arg(args, 0));
    Object values = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    Object dates = Common.parseDateArray(Common.flatten(new Object[] {arg(args, 2)}));
    if (Common.anyIsError(rate, values, dates)) {
      return Errors.VALUE;
    }
    List<Object> cashFlows = (List<Object>) values;
    List<Object> dateList = (List<Object>) dates;
    double result = 0;
    for (int i = 0; i < cashFlows.size(); i++) {
      result =
          Js.plus(
              result,
              Js.divide(
                  asDouble(cashFlows.get(i)),
                  V8Math.pow(
                      Js.plus(1, asDouble(rate)),
                      Js.divide(
                          asDouble(DateTime.DAYS(new Object[] {dateList.get(i), dateList.get(0)})),
                          365))));
    }
    return result;
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }

  private static double asDouble(Object value) {
    return Js.toNumber(value);
  }
}
