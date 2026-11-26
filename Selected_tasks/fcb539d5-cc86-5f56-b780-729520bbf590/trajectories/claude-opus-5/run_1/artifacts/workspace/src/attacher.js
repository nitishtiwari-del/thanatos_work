'use strict';

/**
 * Attach to another process and launch a jHiccup agent in it.
 *
 * Uses HiccupMeterConfiguration to parse and prepare arguments, as the original
 * org.jhiccup.HiccupMeterAttacher does. Where the original uses the JVM attach
 * API, this opens the inspector of the target Node.js process (by signalling
 * it) and makes it import the agent module.
 */

const io = require('./java/io');
const { HiccupMeterConfiguration, defaultHiccupLogFileName } = require('./index');
const { evaluateInProcess } = require('./inspector');
const { JavaThrowable, ioException } = require('./java/throwable');

const ATTACH_TIMEOUT_MILLIS = 10000;

function attachNotSupportedException(message) {
  return new JavaThrowable('com.sun.tools.attach.AttachNotSupportedException', message);
}

/** VirtualMachine.attach(pid): fails the way the attach API fails. */
function checkTargetProcess(pid) {
  if (!/^[+-]?[0-9]+$/.test(pid) || Math.abs(Number(pid)) > 2147483647) {
    throw attachNotSupportedException('Invalid process identifier');
  }
  if (Number(pid) <= 0) {
    // Signalling a process group is never an attach, so refuse it outright.
    throw ioException('No such process');
  }
  try {
    process.kill(Number(pid), 0);
  } catch (error) {
    if (error.code === 'ESRCH') {
      throw ioException('No such process');
    }
    if (error.code === 'EPERM') {
      throw ioException('Operation not permitted');
    }
    throw ioException(io.errnoMessage(error));
  }
}

async function loadAgent(pid, agentFileName, agentArgs) {
  // Loaded with require(): the inspector's evaluation context has no dynamic
  // import callback, and the agent has to run in the target's own module
  // registry anyway.
  const file = JSON.stringify(agentFileName);
  const expression = '(() => {'
    + " const module = process.getBuiltinModule('module');"
    + ` const load = module.createRequire(${file});`
    + ` return load(${file}).agentmain(${JSON.stringify(agentArgs === null ? '' : agentArgs)});`
    + '})()';
  process.kill(Number(pid), 'SIGUSR1');
  const result = await evaluateInProcess(expression, Date.now() + ATTACH_TIMEOUT_MILLIS);
  if (result === null) {
    throw attachNotSupportedException('Unable to open socket file: target process not responding '
      + 'or HotSpot VM not loaded');
  }
  if (result.result && result.result.exceptionDetails) {
    throw new JavaThrowable('com.sun.tools.attach.AgentInitializationException',
      result.result.exceptionDetails.text);
  }
}

async function main(args) {
  const config = new HiccupMeterConfiguration(args, defaultHiccupLogFileName);

  if (config.error) {
    io.exit(1);
  }

  if (!config.attachToProcess) {
    io.err.println('HiccupMeterAttacher: must be used with -p option.');
    io.exit(1);
  }

  try {
    // We are supposed to attach to another process and launch a jHiccup agent
    // there, not here.
    if (config.verbose) {
      io.out.println(`Attaching to process ${config.pidOfProcessToAttachTo}`
        + ` and launching jHiccup agent from jar ${config.agentJarFileName}`
        + ` with args: ${config.agentArgs}`);
    }
    checkTargetProcess(config.pidOfProcessToAttachTo);
    await loadAgent(config.pidOfProcessToAttachTo, config.agentJarFileName, config.agentArgs);
    io.exit(0);
  } catch (error) {
    if (!(error instanceof JavaThrowable)) {
      throw error;
    }
    // The original prints the stack trace of the attach failure.
    io.err.println(String(error));
    io.exit(1);
  }
}

module.exports = { main };
