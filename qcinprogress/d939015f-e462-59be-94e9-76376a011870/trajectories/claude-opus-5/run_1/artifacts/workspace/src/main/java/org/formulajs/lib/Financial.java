// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.HashMap;
import java.util.Map;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSNumber;

/** The financial functions. */
public final class Financial {
  private Financial() {}

  private static boolean validDate(Object d) {
    if (!JS.truthy(d)) {
      return false;
    }
    if (!(d instanceof JSDate date)) {
      return false;
    }
    return !Double.isNaN(date.getTime());
  }

  private static Object ensureDate(Object d) {
    return d instanceof JSDate ? d : JSDate.of(d);
  }

  /** The last coupon date before settlement. */
  private static JSDate lastCoupDateBeforeSettlement(JSDate settlement, Object maturity, double frequency) {
    JSDate date = (JSDate) Common.parseDate(maturity);
    date.setFullYear(settlement.getFullYear());
    if (date.time() < settlement.time()) {
      date.setFullYear(date.getFullYear() + 1);
    }
    while (date.time() > settlement.time()) {
      date.setMonth(date.getMonth() + -12 / frequency);
    }
    return date;
  }

  private static Object validateFrequency(Object frequencyArg) {
    Object frequency = Common.parseNumber(frequencyArg);
    if (!JS.strictEquals(frequency, Double.valueOf(1)) && !JS.strictEquals(frequency, Double.valueOf(2))
        && !JS.strictEquals(frequency, Double.valueOf(4))) {
      return Errors.NUM;
    }
    return frequency;
  }

  private static Object validateBasis(Object basisArg) {
    Object basis = Common.parseNumber(basisArg);
    for (int i = 0; i <= 4; i++) {
      if (JS.strictEquals(basis, Double.valueOf(i))) {
        return basis;
      }
    }
    return Errors.NUM;
  }

  public static Object ACCRINT(Object issueArg, Object firstInterestArg, Object settlementArg, Object rate,
      Object par, Object frequencyArg, Object basisArg) {
    Object issue = ensureDate(issueArg);
    Object firstInterest = ensureDate(firstInterestArg);
    Object settlement = ensureDate(settlementArg);
    Object frequency = validateFrequency(frequencyArg);
    Object basis = validateBasis(basisArg);
    if (JS.truthy(Common.anyError(frequency, basis))) {
      return Errors.NUM;
    }
    if (!validDate(issue) || !validDate(firstInterest) || !validDate(settlement)) {
      return Errors.VALUE;
    }
    if (JS.le(rate, 0.0) || JS.le(par, 0.0)) {
      return Errors.NUM;
    }
    if (JS.le(settlement, issue)) {
      return Errors.NUM;
    }
    Object parValue = JS.truthy(par) ? par : Double.valueOf(0);
    Object basisValue = JS.truthy(basis) ? basis : Double.valueOf(0);
    return Double.valueOf(JS.toNumber(parValue) * JS.toNumber(rate)
        * JS.toNumber(DateTime.YEARFRAC(issue, settlement, basisValue)));
  }

  public static Object COUPDAYS(Object settlementArg, Object maturityArg, Object frequencyArg, Object basisArg) {
    Object basis = validateBasis(basisArg);
    Object frequency = validateFrequency(frequencyArg);
    Object settlement = Common.parseDate(settlementArg);
    Object maturity = Common.parseDate(maturityArg);
    if (JS.truthy(Common.anyError(settlement, maturity))) {
      return Errors.VALUE;
    }
    if (JS.truthy(Common.anyError(frequency, basis)) || JS.ge(settlement, maturity)) {
      return Errors.NUM;
    }
    if (JS.strictEquals(basis, Double.valueOf(1))) {
      JSDate date = lastCoupDateBeforeSettlement((JSDate) settlement, maturity, JS.d(frequency));
      JSDate nextDate = (JSDate) Common.parseDate(date);
      nextDate.setMonth(nextDate.getMonth() + 12 / JS.d(frequency));
      return DateTime.DATEDIF(date, nextDate, "D");
    }
    double numOfDays;
    double basisValue = JS.d(basis);
    if (basisValue == 0 || basisValue == 2 || basisValue == 4) {
      numOfDays = 360;
    } else if (basisValue == 3) {
      numOfDays = 365;
    } else {
      return Errors.NUM;
    }
    return Double.valueOf(numOfDays / JS.d(frequency));
  }

  public static Object CUMIPMT(Object rateArg, Object nperArg, Object pvArg, Object startPeriodArg,
      Object endPeriod, Object type) {
    Object rate = Common.parseNumber(rateArg);
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    if (Common.anyIsError(rate, nper, pv)) {
      return Errors.VALUE;
    }
    if (JS.d(rate) <= 0 || JS.d(nper) <= 0 || JS.d(pv) <= 0) {
      return Errors.NUM;
    }
    if (JS.lt(startPeriodArg, 1.0) || JS.lt(endPeriod, 1.0) || JS.gt(startPeriodArg, endPeriod)) {
      return Errors.NUM;
    }
    if (!JS.strictEquals(type, Double.valueOf(0)) && !JS.strictEquals(type, Double.valueOf(1))) {
      return Errors.NUM;
    }
    Object payment = PMT(rate, nper, pv, Double.valueOf(0), type);
    double interest = 0;
    double startPeriod = JS.toNumber(startPeriodArg);
    if (startPeriod == 1) {
      if (JS.strictEquals(type, Double.valueOf(0))) {
        interest = -JS.d(pv);
      }
      startPeriod++;
    }
    for (double i = startPeriod; i <= JS.toNumber(endPeriod); i++) {
      interest += JS.strictEquals(type, Double.valueOf(1))
          ? JS.toNumber(FV(rate, Double.valueOf(i - 2), payment, pv, Double.valueOf(1))) - JS.toNumber(payment)
          : JS.toNumber(FV(rate, Double.valueOf(i - 1), payment, pv, Double.valueOf(0)));
    }
    interest *= JS.d(rate);
    return Double.valueOf(interest);
  }

  public static Object CUMPRINC(Object rateArg, Object nperArg, Object pvArg, Object startPeriodArg, Object end,
      Object type) {
    Object rate = Common.parseNumber(rateArg);
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    if (Common.anyIsError(rate, nper, pv)) {
      return Errors.VALUE;
    }
    if (JS.d(rate) <= 0 || JS.d(nper) <= 0 || JS.d(pv) <= 0) {
      return Errors.NUM;
    }
    if (JS.lt(startPeriodArg, 1.0) || JS.lt(end, 1.0) || JS.gt(startPeriodArg, end)) {
      return Errors.NUM;
    }
    if (!JS.strictEquals(type, Double.valueOf(0)) && !JS.strictEquals(type, Double.valueOf(1))) {
      return Errors.NUM;
    }
    Object payment = PMT(rate, nper, pv, Double.valueOf(0), type);
    double principal = 0;
    double startPeriod = JS.toNumber(startPeriodArg);
    if (startPeriod == 1) {
      principal = JS.strictEquals(type, Double.valueOf(0))
          ? JS.toNumber(payment) + JS.d(pv) * JS.d(rate)
          : JS.toNumber(payment);
      startPeriod++;
    }
    for (double i = startPeriod; i <= JS.toNumber(end); i++) {
      principal += JS.gt(type, 0.0)
          ? JS.toNumber(payment)
              - (JS.toNumber(FV(rate, Double.valueOf(i - 2), payment, pv, Double.valueOf(1)))
                  - JS.toNumber(payment)) * JS.d(rate)
          : JS.toNumber(payment)
              - JS.toNumber(FV(rate, Double.valueOf(i - 1), payment, pv, Double.valueOf(0))) * JS.d(rate);
    }
    return Double.valueOf(principal);
  }

  public static Object DB(Object costArg, Object salvageArg, Object lifeArg, Object periodArg, Object monthArg) {
    Object month = JS.isUndefined(monthArg) ? Double.valueOf(12) : monthArg;
    Object cost = Common.parseNumber(costArg);
    Object salvage = Common.parseNumber(salvageArg);
    Object life = Common.parseNumber(lifeArg);
    Object period = Common.parseNumber(periodArg);
    month = Common.parseNumber(month);
    if (Common.anyIsError(cost, salvage, life, period, month)) {
      return Errors.VALUE;
    }
    if (JS.d(cost) < 0 || JS.d(salvage) < 0 || JS.d(life) < 0 || JS.d(period) < 0) {
      return Errors.NUM;
    }
    double monthValue = JS.d(month);
    if (!(monthValue >= 1 && monthValue <= 12 && monthValue == Math.floor(monthValue))) {
      return Errors.NUM;
    }
    if (JS.d(period) > JS.d(life)) {
      return Errors.NUM;
    }
    if (JS.d(salvage) >= JS.d(cost)) {
      return Double.valueOf(0);
    }
    String rateText = JSNumber.toFixed(1 - StrictMath.pow(JS.d(salvage) / JS.d(cost), 1 / JS.d(life)), 3);
    double rate = JS.toNumber(rateText);
    double initial = (JS.d(cost) * rate * monthValue) / 12;
    double total = initial;
    double current = 0;
    double ceiling = JS.d(period) == JS.d(life) ? JS.d(life) - 1 : JS.d(period);
    for (double i = 2; i <= ceiling; i++) {
      current = (JS.d(cost) - total) * rate;
      total += current;
    }
    if (JS.d(period) == 1) {
      return Double.valueOf(initial);
    } else if (JS.d(period) == JS.d(life)) {
      return Double.valueOf((JS.d(cost) - total) * rate);
    }
    return Double.valueOf(current);
  }

  public static Object DDB(Object costArg, Object salvageArg, Object lifeArg, Object periodArg, Object factorArg) {
    Object factor = JS.isUndefined(factorArg) ? Double.valueOf(2) : factorArg;
    Object cost = Common.parseNumber(costArg);
    Object salvage = Common.parseNumber(salvageArg);
    Object life = Common.parseNumber(lifeArg);
    Object period = Common.parseNumber(periodArg);
    factor = Common.parseNumber(factor);
    if (Common.anyIsError(cost, salvage, life, period, factor)) {
      return Errors.VALUE;
    }
    if (JS.d(cost) < 0 || JS.d(salvage) < 0 || JS.d(life) < 0 || JS.d(period) < 0 || JS.d(factor) <= 0) {
      return Errors.NUM;
    }
    if (JS.d(period) > JS.d(life)) {
      return Errors.NUM;
    }
    if (JS.d(salvage) >= JS.d(cost)) {
      return Double.valueOf(0);
    }
    double total = 0;
    double current = 0;
    for (double i = 1; i <= JS.d(period); i++) {
      current = Math.min((JS.d(cost) - total) * (JS.d(factor) / JS.d(life)),
          JS.d(cost) - JS.d(salvage) - total);
      total += current;
    }
    return Double.valueOf(current);
  }

  public static Object DISC(Object settlementArg, Object maturityArg, Object prArg, Object redemptionArg,
      Object basisArg) {
    Object settlement = Common.parseDate(settlementArg);
    Object maturity = Common.parseDate(maturityArg);
    Object pr = Common.parseNumber(prArg);
    Object redemption = Common.parseNumber(redemptionArg);
    Object basis = Common.parseNumber(basisArg);
    basis = JS.truthy(basis) ? basis : Double.valueOf(0);
    if (Common.anyIsError(settlement, maturity, pr, redemption, basis)) {
      return Errors.VALUE;
    }
    if (JS.d(pr) <= 0 || JS.d(redemption) <= 0) {
      return Errors.NUM;
    }
    if (JS.ge(settlement, maturity)) {
      return Errors.VALUE;
    }
    double basisVal;
    Object diff;
    double which = JS.d(basis);
    if (which == 0) {
      basisVal = 360;
      diff = DateTime.DAYS360(settlement, maturity, Boolean.FALSE);
    } else if (which == 1) {
      basisVal = 365;
      diff = DateTime.DATEDIF(settlement, maturity, "D");
    } else if (which == 2) {
      basisVal = 360;
      diff = DateTime.DATEDIF(settlement, maturity, "D");
    } else if (which == 3) {
      basisVal = 365;
      diff = DateTime.DATEDIF(settlement, maturity, "D");
    } else if (which == 4) {
      basisVal = 360;
      diff = DateTime.DAYS360(settlement, maturity, Boolean.TRUE);
    } else {
      return Errors.NUM;
    }
    return Double.valueOf(((JS.d(redemption) - JS.d(pr)) / JS.d(redemption) * basisVal) / JS.toNumber(diff));
  }

  public static Object DOLLARDE(Object fractionalDollarArg, Object fractionArg) {
    Object fractionalDollar = Common.parseNumber(fractionalDollarArg);
    Object fraction = Common.parseNumber(fractionArg);
    if (Common.anyIsError(fractionalDollar, fraction)) {
      return Errors.VALUE;
    }
    if (JS.d(fraction) < 0) {
      return Errors.NUM;
    }
    if (JS.d(fraction) >= 0 && JS.d(fraction) < 1) {
      return Errors.DIV0;
    }
    double fractionValue = JSNumber.parseInt(JSNumber.toStr(JS.d(fraction)), 10);
    double result = JSNumber.parseInt(JSNumber.toStr(JS.d(fractionalDollar)), 10);
    result += ((JS.d(fractionalDollar) % 1) * StrictMath.pow(10,
        Math.ceil(StrictMath.log(fractionValue) / 2.302585092994046))) / fractionValue;
    double power = StrictMath.pow(10, Math.ceil(StrictMath.log(fractionValue) / 0.6931471805599453) + 1);
    result = JS.round(result * power) / power;
    return Double.valueOf(result);
  }

  public static Object DOLLARFR(Object decimalDollarArg, Object fractionArg) {
    Object decimalDollar = Common.parseNumber(decimalDollarArg);
    Object fraction = Common.parseNumber(fractionArg);
    if (Common.anyIsError(decimalDollar, fraction)) {
      return Errors.VALUE;
    }
    if (JS.d(fraction) < 0) {
      return Errors.NUM;
    }
    if (JS.d(fraction) >= 0 && JS.d(fraction) < 1) {
      return Errors.DIV0;
    }
    double fractionValue = JSNumber.parseInt(JSNumber.toStr(JS.d(fraction)), 10);
    double result = JSNumber.parseInt(JSNumber.toStr(JS.d(decimalDollar)), 10);
    result += (JS.d(decimalDollar) % 1)
        * StrictMath.pow(10, -Math.ceil(StrictMath.log(fractionValue) / 2.302585092994046)) * fractionValue;
    return Double.valueOf(result);
  }

  public static Object EFFECT(Object nominalRateArg, Object nperyArg) {
    Object nominalRate = Common.parseNumber(nominalRateArg);
    Object npery = Common.parseNumber(nperyArg);
    if (Common.anyIsError(nominalRate, npery)) {
      return Errors.VALUE;
    }
    if (JS.d(nominalRate) <= 0 || JS.d(npery) < 1) {
      return Errors.NUM;
    }
    double periods = JSNumber.parseInt(JSNumber.toStr(JS.d(npery)), 10);
    return Double.valueOf(StrictMath.pow(1 + JS.d(nominalRate) / periods, periods) - 1);
  }

  public static Object FV(Object rateArg, Object nperArg, Object paymentArg, Object valueArg, Object typeArg) {
    Object value = JS.truthy(valueArg) ? valueArg : Double.valueOf(0);
    Object type = JS.truthy(typeArg) ? typeArg : Double.valueOf(0);
    Object rate = Common.parseNumber(rateArg);
    Object nper = Common.parseNumber(nperArg);
    Object payment = Common.parseNumber(paymentArg);
    value = Common.parseNumber(value);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, nper, payment, value, type)) {
      return Errors.VALUE;
    }
    double result;
    if (JS.d(rate) == 0) {
      result = JS.d(value) + JS.d(payment) * JS.d(nper);
    } else {
      double term = StrictMath.pow(1 + JS.d(rate), JS.d(nper));
      result = JS.strictEquals(type, Double.valueOf(1))
          ? JS.d(value) * term + (JS.d(payment) * (1 + JS.d(rate)) * (term - 1)) / JS.d(rate)
          : JS.d(value) * term + (JS.d(payment) * (term - 1)) / JS.d(rate);
    }
    return Double.valueOf(-result);
  }

  public static Object FVSCHEDULE(Object principalArg, Object scheduleArg) {
    Object principal = Common.parseNumber(principalArg);
    Object schedule = Common.parseNumberArray(Common.flatten(scheduleArg));
    if (Common.anyIsError(principal, schedule)) {
      return Errors.VALUE;
    }
    JSArray rates = (JSArray) schedule;
    int n = rates.length();
    double future = JS.d(principal);
    for (int i = 0; i < n; i++) {
      future *= 1 + JS.toNumber(rates.get(i));
    }
    return Double.valueOf(future);
  }

  public static Object IPMT(Object rateArg, Object perArg, Object nperArg, Object pvArg, Object fvArg,
      Object typeArg) {
    Object fv = JS.truthy(fvArg) ? fvArg : Double.valueOf(0);
    Object type = JS.truthy(typeArg) ? typeArg : Double.valueOf(0);
    Object rate = Common.parseNumber(rateArg);
    Object per = Common.parseNumber(perArg);
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, per, nper, pv, fv, type)) {
      return Errors.VALUE;
    }
    Object payment = PMT(rate, nper, pv, fv, type);
    double interest;
    if (JS.d(per) == 1) {
      interest = JS.strictEquals(type, Double.valueOf(1)) ? 0 : -JS.d(pv);
    } else {
      interest = JS.strictEquals(type, Double.valueOf(1))
          ? JS.toNumber(FV(rate, Double.valueOf(JS.d(per) - 2), payment, pv, Double.valueOf(1)))
              - JS.toNumber(payment)
          : JS.toNumber(FV(rate, Double.valueOf(JS.d(per) - 1), payment, pv, Double.valueOf(0)));
    }
    return Double.valueOf(interest * JS.d(rate));
  }

  public static Object IRR(Object valuesArg, Object guessArg) {
    Object guess = JS.isNumber(guessArg) ? guessArg
        : JS.isUndefined(guessArg) ? Double.valueOf(0.1) : Common.parseNumber(guessArg);
    JSArray filtered = Common.flatten(valuesArg).filter(Common::isDefined);
    Object values = Common.parseNumberArray(filtered);
    if (Common.anyIsError(values, guess)) {
      return Errors.VALUE;
    }
    JSArray valueArray = (JSArray) values;
    final double[] cashFlows = new double[valueArray.length()];
    boolean positive = false;
    boolean negative = false;
    for (int i = 0; i < valueArray.length(); i++) {
      cashFlows[i] = JS.toNumber(valueArray.get(i));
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

    Map<Double, Double> npvCache = new HashMap<>();
    java.util.function.DoubleUnaryOperator cachedNpv = rate -> {
      double roundedRate = JS.round(rate * 1e10) / 1e10;
      Double cached = npvCache.get(roundedRate);
      if (cached != null) {
        return cached;
      }
      double result = npv(cashFlows, roundedRate);
      npvCache.put(roundedRate, result);
      return result;
    };

    double epsMax = 1e-10;
    int maxIterations = 1000;
    double rate = JS.toNumber(guess);
    double prevRate = rate;
    int iteration = 0;
    while (iteration < maxIterations) {
      double currentNpv = cachedNpv.applyAsDouble(rate);
      if (Math.abs(currentNpv) < epsMax) {
        return Double.valueOf(rate);
      }
      if (iteration > 0 && Math.abs(rate - prevRate) < epsMax * 10) {
        break;
      }
      double delta = Math.max(0.0001, Math.abs(rate * 0.0001));
      double derivNpv = (cachedNpv.applyAsDouble(rate + delta) - currentNpv) / delta;
      if (Math.abs(derivNpv) < epsMax) {
        break;
      }
      prevRate = rate;
      double newtonStep = currentNpv / derivNpv;
      double maxStep = Math.max(0.1, Math.abs(rate) * 0.5);
      if (Math.abs(newtonStep) > maxStep) {
        rate -= JS.sign(newtonStep) * maxStep;
      } else {
        rate -= newtonStep;
      }
      if (rate <= -1) {
        rate = -0.99999999;
      }
      if (rate > 1000) {
        rate = 1000;
      }
      iteration++;
    }

    double npvAtRate = cachedNpv.applyAsDouble(rate);
    if (Math.abs(npvAtRate) < epsMax) {
      return Double.valueOf(rate);
    }

    double a;
    double b;
    if (npvAtRate > 0) {
      a = rate;
      b = rate + 0.1;
      while (cachedNpv.applyAsDouble(b) > 0 && b < 1000) {
        b = b * 2 + 0.1;
      }
      if (b >= 1000) {
        return Double.valueOf(rate);
      }
    } else {
      b = rate;
      a = Math.max(-0.99999999, rate - 0.1);
      while (cachedNpv.applyAsDouble(a) < 0 && a > -0.99999999) {
        a = Math.max(-0.99999999, a - 0.1);
      }
      if (a <= -0.99999999) {
        return Double.valueOf(rate);
      }
    }

    double c = Double.NaN;
    for (int i = 0; i < maxIterations; i++) {
      c = (a + b) / 2;
      double npvC = cachedNpv.applyAsDouble(c);
      if (Math.abs(npvC) < epsMax || Math.abs(b - a) < epsMax) {
        return Double.valueOf(c);
      }
      if (npvC * cachedNpv.applyAsDouble(a) < 0) {
        b = c;
      } else {
        a = c;
      }
    }
    return Double.valueOf(c);
  }

  private static double npv(double[] cashFlows, double rateArg) {
    double rate = rateArg;
    if (rate <= -1) {
      rate = -0.999999999;
    }
    double result = cashFlows[0];
    double r = 1 + rate;
    double factor = 1;
    for (int i = 1; i < cashFlows.length; i++) {
      factor *= r;
      result += cashFlows[i] / factor;
    }
    return result;
  }

  public static Object ISPMT(Object rateArg, Object perArg, Object nperArg, Object pvArg) {
    Object rate = Common.parseNumber(rateArg);
    Object per = Common.parseNumber(perArg);
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    if (Common.anyIsError(rate, per, nper, pv)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JS.d(pv) * JS.d(rate) * (JS.d(per) / JS.d(nper) - 1));
  }

  public static Object MIRR(Object valuesArg, Object financeRateArg, Object reinvestRateArg) {
    Object values = Common.parseNumberArray(Common.flatten(valuesArg));
    Object financeRate = Common.parseNumber(financeRateArg);
    Object reinvestRate = Common.parseNumber(reinvestRateArg);
    if (Common.anyIsError(values, financeRate, reinvestRate)) {
      return Errors.VALUE;
    }
    JSArray valueArray = (JSArray) values;
    int n = valueArray.length();
    JSArray payments = JSArray.empty();
    JSArray incomes = JSArray.empty();
    for (int i = 0; i < n; i++) {
      if (JS.lt(valueArray.get(i), 0.0)) {
        payments.push(valueArray.get(i));
      } else {
        incomes.push(valueArray.get(i));
      }
    }
    double num = -JS.toNumber(NPV(reinvestRate, incomes)) * StrictMath.pow(1 + JS.d(reinvestRate), n - 1);
    double den = JS.toNumber(NPV(financeRate, payments)) * (1 + JS.d(financeRate));
    return Double.valueOf(StrictMath.pow(num / den, 1.0 / (n - 1)) - 1);
  }

  public static Object NOMINAL(Object effectRateArg, Object nperyArg) {
    Object effectRate = Common.parseNumber(effectRateArg);
    Object npery = Common.parseNumber(nperyArg);
    if (Common.anyIsError(effectRate, npery)) {
      return Errors.VALUE;
    }
    if (JS.d(effectRate) <= 0 || JS.d(npery) < 1) {
      return Errors.NUM;
    }
    double periods = JSNumber.parseInt(JSNumber.toStr(JS.d(npery)), 10);
    return Double.valueOf((StrictMath.pow(JS.d(effectRate) + 1, 1 / periods) - 1) * periods);
  }

  public static Object NPER(Object rateArg, Object pmtArg, Object pvArg, Object fvArg, Object typeArg) {
    Object type = JS.isUndefined(typeArg) ? Double.valueOf(0) : typeArg;
    Object fv = JS.isUndefined(fvArg) ? Double.valueOf(0) : fvArg;
    Object rate = Common.parseNumber(rateArg);
    Object pmt = Common.parseNumber(pmtArg);
    Object pv = Common.parseNumber(pvArg);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, pmt, pv, fv, type)) {
      return Errors.VALUE;
    }
    if (JS.d(rate) == 0) {
      return Double.valueOf(-(JS.d(pv) + JS.d(fv)) / JS.d(pmt));
    }
    double num = JS.d(pmt) * (1 + JS.d(rate) * JS.d(type)) - JS.d(fv) * JS.d(rate);
    double den = JS.d(pv) * JS.d(rate) + JS.d(pmt) * (1 + JS.d(rate) * JS.d(type));
    return Double.valueOf(StrictMath.log(num / den) / StrictMath.log(1 + JS.d(rate)));
  }

  public static Object NPV(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray args = (JSArray) parsed;
    double rate = JS.toNumber(args.get(0));
    double value = 0;
    for (int j = 1; j < args.length(); j++) {
      value += JS.toNumber(args.get(j)) / StrictMath.pow(1 + rate, j);
    }
    return Double.valueOf(value);
  }

  public static Object PDURATION(Object rateArg, Object pvArg, Object fvArg) {
    Object rate = Common.parseNumber(rateArg);
    Object pv = Common.parseNumber(pvArg);
    Object fv = Common.parseNumber(fvArg);
    if (Common.anyIsError(rate, pv, fv)) {
      return Errors.VALUE;
    }
    if (JS.d(rate) <= 0) {
      return Errors.NUM;
    }
    return Double.valueOf((StrictMath.log(JS.d(fv)) - StrictMath.log(JS.d(pv)))
        / StrictMath.log(1 + JS.d(rate)));
  }

  public static Object PMT(Object rateArg, Object nperArg, Object pvArg, Object fvArg, Object typeArg) {
    Object fv = JS.truthy(fvArg) ? fvArg : Double.valueOf(0);
    Object type = JS.truthy(typeArg) ? typeArg : Double.valueOf(0);
    Object rate = Common.parseNumber(rateArg);
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, nper, pv, fv, type)) {
      return Errors.VALUE;
    }
    double result;
    if (JS.d(rate) == 0) {
      result = (JS.d(pv) + JS.d(fv)) / JS.d(nper);
    } else {
      double term = StrictMath.pow(1 + JS.d(rate), JS.d(nper));
      result = JS.strictEquals(type, Double.valueOf(1))
          ? ((JS.d(fv) * JS.d(rate)) / (term - 1) + (JS.d(pv) * JS.d(rate)) / (1 - 1 / term)) / (1 + JS.d(rate))
          : (JS.d(fv) * JS.d(rate)) / (term - 1) + (JS.d(pv) * JS.d(rate)) / (1 - 1 / term);
    }
    return Double.valueOf(-result);
  }

  public static Object PPMT(Object rateArg, Object per, Object nperArg, Object pvArg, Object fvArg,
      Object typeArg) {
    Object fv = JS.truthy(fvArg) ? fvArg : Double.valueOf(0);
    Object type = JS.truthy(typeArg) ? typeArg : Double.valueOf(0);
    Object rate = Common.parseNumber(rateArg);
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, nper, pv, fv, type)) {
      return Errors.VALUE;
    }
    Object payment = PMT(rate, nper, pv, fv, type);
    Object interest = IPMT(rate, per, nper, pv, fv, type);
    return Double.valueOf(JS.toNumber(payment) - JS.toNumber(interest));
  }

  public static Object PRICEDISC(Object settlementArg, Object maturityArg, Object discountArg,
      Object redemptionArg, Object basisArg) {
    Object settlement = Common.parseDate(settlementArg);
    Object maturity = Common.parseDate(maturityArg);
    Object discount = Common.parseNumber(discountArg);
    Object redemption = Common.parseNumber(redemptionArg);
    Object basis = Common.parseNumber(basisArg);
    basis = JS.truthy(basis) ? basis : Double.valueOf(0);
    if (Common.anyIsError(settlement, maturity, discount, redemption, basis)) {
      return Errors.VALUE;
    }
    if (JS.d(discount) <= 0 || JS.d(redemption) <= 0) {
      return Errors.NUM;
    }
    if (JS.ge(settlement, maturity)) {
      return Errors.VALUE;
    }
    double basisVal;
    Object diff;
    double which = JS.d(basis);
    if (which == 0) {
      basisVal = 360;
      diff = DateTime.DAYS360(settlement, maturity, Boolean.FALSE);
    } else if (which == 1) {
      basisVal = 365;
      diff = DateTime.DATEDIF(settlement, maturity, "D");
    } else if (which == 2) {
      basisVal = 360;
      diff = DateTime.DATEDIF(settlement, maturity, "D");
    } else if (which == 3) {
      basisVal = 365;
      diff = DateTime.DATEDIF(settlement, maturity, "D");
    } else if (which == 4) {
      basisVal = 360;
      diff = DateTime.DAYS360(settlement, maturity, Boolean.TRUE);
    } else {
      return Errors.NUM;
    }
    return Double.valueOf(JS.d(redemption)
        - (JS.d(discount) * JS.d(redemption) * JS.toNumber(diff)) / basisVal);
  }

  public static Object PV(Object rateArg, Object perArg, Object pmtArg, Object fvArg, Object typeArg) {
    Object fv = JS.truthy(fvArg) ? fvArg : Double.valueOf(0);
    Object type = JS.truthy(typeArg) ? typeArg : Double.valueOf(0);
    Object rate = Common.parseNumber(rateArg);
    Object per = Common.parseNumber(perArg);
    Object pmt = Common.parseNumber(pmtArg);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    if (Common.anyIsError(rate, per, pmt, fv, type)) {
      return Errors.VALUE;
    }
    if (JS.d(rate) == 0) {
      return Double.valueOf(-JS.d(pmt) * JS.d(per) - JS.d(fv));
    }
    return Double.valueOf((((1 - StrictMath.pow(1 + JS.d(rate), JS.d(per))) / JS.d(rate)) * JS.d(pmt)
        * (1 + JS.d(rate) * JS.d(type)) - JS.d(fv)) / StrictMath.pow(1 + JS.d(rate), JS.d(per)));
  }

  public static Object RATE(Object nperArg, Object pmtArg, Object pvArg, Object fvArg, Object typeArg,
      Object guessArg) {
    Object guess = JS.isUndefined(guessArg) ? Double.valueOf(0.1) : guessArg;
    Object fv = JS.isUndefined(fvArg) ? Double.valueOf(0) : fvArg;
    Object type = JS.isUndefined(typeArg) ? Double.valueOf(0) : typeArg;
    Object nper = Common.parseNumber(nperArg);
    Object pmt = Common.parseNumber(pmtArg);
    Object pv = Common.parseNumber(pvArg);
    fv = Common.parseNumber(fv);
    type = Common.parseNumber(type);
    guess = Common.parseNumber(guess);
    if (Common.anyIsError(nper, pmt, pv, fv, type, guess)) {
      return Errors.VALUE;
    }
    double epsMax = 1e-10;
    int iterMax = 100;
    double rate = JS.d(guess);
    double typeValue = JS.truthy(type) ? 1 : 0;
    for (int i = 0; i < iterMax; i++) {
      if (rate <= -1) {
        return Errors.NUM;
      }
      double y;
      double f;
      if (Math.abs(rate) < epsMax) {
        y = JS.d(pv) * (1 + JS.d(nper) * rate) + JS.d(pmt) * (1 + rate * typeValue) * JS.d(nper) + JS.d(fv);
      } else {
        f = StrictMath.pow(1 + rate, JS.d(nper));
        y = JS.d(pv) * f + JS.d(pmt) * (1 / rate + typeValue) * (f - 1) + JS.d(fv);
      }
      if (Math.abs(y) < epsMax) {
        return Double.valueOf(rate);
      }
      double dy;
      if (Math.abs(rate) < epsMax) {
        dy = JS.d(pv) * JS.d(nper) + JS.d(pmt) * typeValue * JS.d(nper);
      } else {
        f = StrictMath.pow(1 + rate, JS.d(nper));
        double df = JS.d(nper) * StrictMath.pow(1 + rate, JS.d(nper) - 1);
        dy = JS.d(pv) * df + JS.d(pmt) * (1 / rate + typeValue) * df
            + JS.d(pmt) * (-1 / (rate * rate)) * (f - 1);
      }
      rate -= y / dy;
    }
    return Double.valueOf(rate);
  }

  public static Object RRI(Object nperArg, Object pvArg, Object fvArg) {
    Object nper = Common.parseNumber(nperArg);
    Object pv = Common.parseNumber(pvArg);
    Object fv = Common.parseNumber(fvArg);
    if (Common.anyIsError(nper, pv, fv)) {
      return Errors.VALUE;
    }
    if (JS.d(nper) == 0 || JS.d(pv) == 0) {
      return Errors.NUM;
    }
    return Double.valueOf(StrictMath.pow(JS.d(fv) / JS.d(pv), 1 / JS.d(nper)) - 1);
  }

  public static Object SLN(Object costArg, Object salvageArg, Object lifeArg) {
    Object cost = Common.parseNumber(costArg);
    Object salvage = Common.parseNumber(salvageArg);
    Object life = Common.parseNumber(lifeArg);
    if (Common.anyIsError(cost, salvage, life)) {
      return Errors.VALUE;
    }
    if (JS.d(life) == 0) {
      return Errors.NUM;
    }
    return Double.valueOf((JS.d(cost) - JS.d(salvage)) / JS.d(life));
  }

  public static Object SYD(Object costArg, Object salvageArg, Object lifeArg, Object perArg) {
    Object cost = Common.parseNumber(costArg);
    Object salvage = Common.parseNumber(salvageArg);
    Object life = Common.parseNumber(lifeArg);
    Object per = Common.parseNumber(perArg);
    if (Common.anyIsError(cost, salvage, life, per)) {
      return Errors.VALUE;
    }
    if (JS.d(life) == 0) {
      return Errors.NUM;
    }
    if (JS.d(per) < 1 || JS.d(per) > JS.d(life)) {
      return Errors.NUM;
    }
    double period = JSNumber.parseInt(JSNumber.toStr(JS.d(per)), 10);
    return Double.valueOf(((JS.d(cost) - JS.d(salvage)) * (JS.d(life) - period + 1) * 2)
        / (JS.d(life) * (JS.d(life) + 1)));
  }

  public static Object TBILLEQ(Object settlementArg, Object maturityArg, Object discountArg) {
    Object settlement = Common.parseDate(settlementArg);
    Object maturity = Common.parseDate(maturityArg);
    Object discount = Common.parseNumber(discountArg);
    if (Common.anyIsError(settlement, maturity, discount)) {
      return Errors.VALUE;
    }
    if (JS.d(discount) <= 0) {
      return Errors.NUM;
    }
    if (JS.gt(settlement, maturity)) {
      return Errors.NUM;
    }
    if (JS.toNumber(maturity) - JS.toNumber(settlement) > 365.0 * 24 * 60 * 60 * 1000) {
      return Errors.NUM;
    }
    return Double.valueOf((365 * JS.d(discount))
        / (360 - JS.d(discount) * JS.toNumber(DateTime.DAYS360(settlement, maturity, Boolean.FALSE))));
  }

  public static Object TBILLPRICE(Object settlementArg, Object maturityArg, Object discountArg) {
    Object settlement = Common.parseDate(settlementArg);
    Object maturity = Common.parseDate(maturityArg);
    Object discount = Common.parseNumber(discountArg);
    if (Common.anyIsError(settlement, maturity, discount)) {
      return Errors.VALUE;
    }
    if (JS.d(discount) <= 0) {
      return Errors.NUM;
    }
    if (JS.gt(settlement, maturity)) {
      return Errors.NUM;
    }
    if (JS.toNumber(maturity) - JS.toNumber(settlement) > 365.0 * 24 * 60 * 60 * 1000) {
      return Errors.NUM;
    }
    return Double.valueOf(100 * (1 - (JS.d(discount)
        * JS.toNumber(DateTime.DAYS360(settlement, maturity, Boolean.FALSE))) / 360));
  }

  public static Object TBILLYIELD(Object settlementArg, Object maturityArg, Object prArg) {
    Object settlement = Common.parseDate(settlementArg);
    Object maturity = Common.parseDate(maturityArg);
    Object pr = Common.parseNumber(prArg);
    if (Common.anyIsError(settlement, maturity, pr)) {
      return Errors.VALUE;
    }
    if (JS.d(pr) <= 0) {
      return Errors.NUM;
    }
    if (JS.gt(settlement, maturity)) {
      return Errors.NUM;
    }
    if (JS.toNumber(maturity) - JS.toNumber(settlement) > 365.0 * 24 * 60 * 60 * 1000) {
      return Errors.NUM;
    }
    return Double.valueOf(((100 - JS.d(pr)) * 360)
        / (JS.d(pr) * JS.toNumber(DateTime.DAYS360(settlement, maturity, Boolean.FALSE))));
  }

  public static Object XIRR(Object valuesArg, Object datesArg, Object guessArg) {
    Object values = Common.parseNumberArray(Common.flatten(valuesArg));
    Object dates = Common.parseDateArray(Common.flatten(datesArg));
    Object guess = Common.parseNumber(guessArg);
    if (Common.anyIsError(values, dates, guess)) {
      return Errors.VALUE;
    }
    JSArray valueArray = (JSArray) values;
    JSArray dateArray = (JSArray) dates;
    boolean positive = false;
    boolean negative = false;
    for (int i = 0; i < valueArray.length(); i++) {
      if (JS.gt(valueArray.get(i), 0.0)) {
        positive = true;
      }
      if (JS.lt(valueArray.get(i), 0.0)) {
        negative = true;
      }
    }
    if (!positive || !negative) {
      return Errors.NUM;
    }
    double resultRate = JS.truthy(guess) ? JS.d(guess) : 0.1;
    double epsMax = 1e-10;
    double newRate;
    double epsRate;
    double resultValue;
    boolean contLoop = true;
    do {
      resultValue = irrResult(valueArray, dateArray, resultRate);
      newRate = resultRate - resultValue / irrResultDeriv(valueArray, dateArray, resultRate);
      epsRate = Math.abs(newRate - resultRate);
      resultRate = newRate;
      contLoop = epsRate > epsMax && Math.abs(resultValue) > epsMax;
    } while (contLoop);
    return Double.valueOf(resultRate);
  }

  private static double irrResult(JSArray values, JSArray dates, double rate) {
    double r = rate + 1;
    double result = JS.toNumber(values.get(0));
    for (int i = 1; i < values.length(); i++) {
      result += JS.toNumber(values.get(i))
          / StrictMath.pow(r, JS.toNumber(DateTime.DAYS(dates.get(i), dates.get(0))) / 365);
    }
    return result;
  }

  private static double irrResultDeriv(JSArray values, JSArray dates, double rate) {
    double r = rate + 1;
    double result = 0;
    for (int i = 1; i < values.length(); i++) {
      double frac = JS.toNumber(DateTime.DAYS(dates.get(i), dates.get(0))) / 365;
      result -= (frac * JS.toNumber(values.get(i))) / StrictMath.pow(r, frac + 1);
    }
    return result;
  }

  public static Object XNPV(Object rateArg, Object valuesArg, Object datesArg) {
    Object rate = Common.parseNumber(rateArg);
    Object values = Common.parseNumberArray(Common.flatten(valuesArg));
    Object dates = Common.parseDateArray(Common.flatten(datesArg));
    if (Common.anyIsError(rate, values, dates)) {
      return Errors.VALUE;
    }
    JSArray valueArray = (JSArray) values;
    JSArray dateArray = (JSArray) dates;
    double result = 0;
    for (int i = 0; i < valueArray.length(); i++) {
      result += JS.toNumber(valueArray.get(i)) / StrictMath.pow(1 + JS.d(rate),
          JS.toNumber(DateTime.DAYS(dateArray.get(i), dateArray.get(0))) / 365);
    }
    return Double.valueOf(result);
  }
}
