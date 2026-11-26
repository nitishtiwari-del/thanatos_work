import { CustomException } from './customException.js';
import { AccessDeniedError, MethodArgumentNotValidError } from './webExceptions.js';
import { logger } from '../logging.js';

/**
 * `GlobalExceptionHandlerController`: maps an exception raised while handling a request to the
 * status it is reported with.
 *
 * The handler bodies all call `response.sendError(status, message)`, and the error page that
 * would render that message is never reached, so only the status is observable.
 */
export function resolveExceptionStatus(error) {
  if (error instanceof CustomException) {
    return error.httpStatus;
  }
  if (error instanceof MethodArgumentNotValidError) {
    return 400;
  }
  if (error instanceof AccessDeniedError) {
    return 403;
  }
  logger.error('Unhandled exception', error);
  return 500;
}
