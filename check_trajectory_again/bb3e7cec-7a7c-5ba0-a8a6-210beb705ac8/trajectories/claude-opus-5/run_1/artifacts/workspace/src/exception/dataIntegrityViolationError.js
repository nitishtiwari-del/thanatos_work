/** A constraint violation from the store; nothing handles it, so it surfaces as a 500. */
export class DataIntegrityViolationError extends Error {
  constructor(message) {
    super(message);
    this.name = 'DataIntegrityViolationException';
  }
}
