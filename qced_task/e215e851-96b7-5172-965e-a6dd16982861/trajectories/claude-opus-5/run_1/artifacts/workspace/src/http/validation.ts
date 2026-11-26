import { instanceToPlain, plainToInstance } from 'class-transformer';
import { validate, ValidationError } from 'class-validator';

import { BadRequestException } from './exceptions';

/** Options shared by every payload validation in the application. */
const VALIDATOR_OPTIONS = {
  whitelist: true,
  forbidNonWhitelisted: false,
};

/**
 * Flattens a (possibly nested) validation error tree into the flat list of
 * human readable messages the API returns.
 */
function flattenValidationErrors(errors: ValidationError[]): string[] {
  return errors.flatMap((error) => {
    const own = error.constraints ? Object.values(error.constraints) : [];
    const children = error.children?.length
      ? flattenValidationErrors(error.children)
      : [];
    return [...own, ...children];
  });
}

/**
 * Validates and sanitises an incoming payload against a DTO class.
 *
 * Properties without validation decorators are stripped, so a client cannot
 * smuggle extra fields into the persistence layer. A missing payload is
 * validated as an empty object and a non-object payload is validated against
 * the bare DTO, which reports every required property as missing.
 */
export async function validatePayload<T extends object>(
  dto: new () => T,
  payload: unknown,
): Promise<T> {
  const plain = payload === undefined || payload === null ? {} : payload;
  let entity = plainToInstance(dto, plain) as T;

  if (entity === null || typeof entity !== 'object') {
    entity = { constructor: dto } as unknown as T;
  } else if (entity.constructor !== dto) {
    // Arrays and other exotic payloads keep their own constructor; point it at
    // the DTO so the declared constraints are the ones evaluated.
    Object.defineProperty(entity, 'constructor', {
      value: dto,
      configurable: true,
      writable: true,
    });
  }

  const errors = await validate(entity, VALIDATOR_OPTIONS);
  if (errors.length > 0) {
    throw new BadRequestException(flattenValidationErrors(errors));
  }

  return instanceToPlain(entity) as T;
}
