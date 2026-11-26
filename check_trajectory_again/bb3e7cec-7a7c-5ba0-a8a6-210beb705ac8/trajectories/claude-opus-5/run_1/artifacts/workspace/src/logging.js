/** Minimal logger standing in for SLF4J; the log text itself is not part of the API. */

function emit(level, message, ...details) {
  const line = `${new Date().toISOString()} ${level.padEnd(5)} ${message}`;
  if (level === 'ERROR') {
    console.error(line, ...details);
  } else if (level !== 'DEBUG' || process.env.LOG_LEVEL === 'DEBUG') {
    console.log(line, ...details);
  }
}

export const logger = {
  info: (message, ...details) => emit('INFO', message, ...details),
  warn: (message, ...details) => emit('WARN', message, ...details),
  error: (message, ...details) => emit('ERROR', message, ...details),
  debug: (message, ...details) => emit('DEBUG', message, ...details),
};
