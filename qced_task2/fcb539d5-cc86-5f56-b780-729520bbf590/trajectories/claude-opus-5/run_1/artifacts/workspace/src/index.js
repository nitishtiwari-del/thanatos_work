/**
 * jHiccup: a platform pause ("hiccup") measurement tool.
 *
 * This module is the package's API. The commands in `bin/` are thin wrappers
 * around the `main` functions exported here.
 */

export {
  HiccupMeter,
  HiccupMeterConfiguration,
  agentmain,
  commonMain,
  parseAgentArgs,
  defaultHiccupLogFileName,
  versionString,
  VERSION,
  main as hiccupMeterMain,
} from './hiccup-meter.js';

export { main as hiccupMeterAttacherMain } from './hiccup-meter-attacher.js';
export { Idle, main as idleMain } from './idle.js';
export { main as jHiccupMain, JHICCUP_VERSION } from './jhiccup.js';
export { HistogramLogProcessor, main as histogramLogProcessorMain } from './hdr/log-processor.js';
export { Histogram } from './hdr/histogram.js';
export { DoubleHistogram } from './hdr/double-histogram.js';
export { HistogramLogReader } from './hdr/log-reader.js';
export { HistogramLogWriter } from './hdr/log-writer.js';
export { SingleWriterRecorder } from './hdr/recorder.js';
