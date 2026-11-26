package org.formulajs;

import org.formulajs.formula.Common;
import org.formulajs.formula.CriteriaEval;
import org.formulajs.formula.DateUtil;
import org.formulajs.formula.DateTime;
import org.formulajs.formula.Database;
import org.formulajs.formula.Engineering;
import org.formulajs.formula.Errors;
import org.formulajs.formula.Financial;
import org.formulajs.formula.Information;
import org.formulajs.formula.Logical;
import org.formulajs.formula.LookupReference;
import org.formulajs.formula.MathTrig;
import org.formulajs.formula.Statistical;
import org.formulajs.formula.Symbols;
import org.formulajs.formula.Text;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsDate;
import org.formulajs.js.Undefined;
import org.junit.jupiter.api.Test;

/** The tests ported from database.js. */
final class DatabaseTest {

  @Test
  void database_DAVERAGE() {
    JsHelper.assertDeep(12.0, Database.DAVERAGE(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 8.0), JsArray.of("Age", 20.0, 12.0, 14.0, 15.0, 8.0, 9.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(10.75, Database.DAVERAGE(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 8.0), JsArray.of("Age", 20.0, 12.0, 14.0, 15.0, 8.0, 9.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10", ">9"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DAVERAGE(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 8.0), JsArray.of("Age", 20.0, 12.0, 14.0, 15.0, 8.0, 9.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10", ">9"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(10.75, Database.DAVERAGE(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 8.0), JsArray.of("Age", 20.0, 12.0, 14.0, 15.0, 8.0, 9.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10", ">9"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DCOUNT() {
    JsHelper.assertDeep(2.0, Database.DCOUNT(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DCOUNT(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(2.0, Database.DCOUNT(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DCOUNTA() {
    JsHelper.assertDeep(1.0, Database.DCOUNTA(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", null, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DCOUNTA(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", null, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(1.0, Database.DCOUNTA(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", null, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DGET() {
    JsHelper.assertDeep(14.0, Database.DGET(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">16"))}));
    JsHelper.assertDeep(Errors.NUM, Database.DGET(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DGET(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">20"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DGET(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">16"))}));
    JsHelper.assertDeep(14.0, Database.DGET(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">16"))}));
  }

  @Test
  void database_DMAX() {
    JsHelper.assertDeep(14.0, Database.DMAX(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(14.0, Database.DMAX(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 10.0, 10.0, 9.0, 14.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(14.0, Database.DMAX(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DMAX(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(14.0, Database.DMAX(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DMIN() {
    JsHelper.assertDeep(10.0, Database.DMIN(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DMIN(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(10.0, Database.DMIN(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DPRODUCT() {
    JsHelper.assertDeep(140.0, Database.DPRODUCT(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DPRODUCT(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(140.0, Database.DPRODUCT(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DSTDEV() {
    JsHelper.assertDeep(2.8635642126552705, Database.DSTDEV(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DSTDEV(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"))}));
    JsHelper.assertDeep(2.8635642126552705, Database.DSTDEV(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"))}));
  }

  @Test
  void database_DSTDEVP() {
    JsHelper.assertDeep(2.5612496949731396, Database.DSTDEVP(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DSTDEVP(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"))}));
    JsHelper.assertDeep(2.5612496949731396, Database.DSTDEVP(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"))}));
  }

  @Test
  void database_DSUM() {
    JsHelper.assertDeep(24.0, Database.DSUM(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DSUM(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(24.0, Database.DSUM(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DVAR() {
    JsHelper.assertDeep(8.0, Database.DVAR(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DVAR(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(8.0, Database.DVAR(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

  @Test
  void database_DVARP() {
    JsHelper.assertDeep(4.0, Database.DVARP(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield", JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(Errors.VALUE, Database.DVARP(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), Undefined.VALUE, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
    JsHelper.assertDeep(4.0, Database.DVARP(new Object[] {JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 12.0), JsArray.of("Age", 20.0, 12.0, 14.0, 16.0, 8.0, 11.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), 3.0, JsArray.of(JsArray.of("Height", ">10"), JsArray.of("Age", ">14"))}));
  }

}