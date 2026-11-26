'use strict';

// The jHiccup package's main module. It exports the port of the original's
// HiccupMeterConfiguration (as used by the original JUnit tests).

export { HiccupMeterConfiguration, defaultHiccupLogFileName, fillInPidAndDate, VERSION }
  from './hiccupmeter.js';
export { HiccupMeter, agentmain } from './meter.js';
