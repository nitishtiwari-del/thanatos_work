/** An application error carrying the HTTP status it should be reported with. */
export class CustomException extends Error {
  constructor(message, httpStatus) {
    super(message);
    this.name = 'CustomException';
    this.httpStatus = httpStatus;
  }
}
