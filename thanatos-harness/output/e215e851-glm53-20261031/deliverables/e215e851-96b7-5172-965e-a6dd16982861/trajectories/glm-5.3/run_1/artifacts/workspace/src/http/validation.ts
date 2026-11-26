import { ValidationError, validate } from 'class-validator';
import { ClassConstructor, plainToInstance } from 'class-transformer';

import { BadRequestException } from './exceptions';

const VALIDATOR_OPTIONS = {
  forbidUnknownValues: false,
  whitelist: true,
  forbidNonWhitelisted: false,
};

/** Built-in types whose `constructor` property is left alone. */
const BUILT_IN_TYPES = [Date, RegExp, Error, Map, Set, WeakMap, WeakSet];

/**
 * Validates a request body against a DTO class and returns the transformed
 * instance. Unknown properties are stripped, and validation failures answer
 * with a `BadRequestException` listing every constraint message, in the order
 * the validators ran before.
 */
export async function validateBody<T extends object>(
  value: unknown,
  metatype: ClassConstructor<T>,
): Promise<T> {
  const originalValue = value;
  const body = value == null ? {} : value;
  const isPrimitive = isPrimitiveValue(body);

  stripProtoKeys(body);

  const originalEntity = plainToInstance(metatype, body as object);
  let entity: object = originalEntity;
  if (entity.constructor !== metatype) {
    if (isPrimitive) {
      entity = { constructor: metatype };
    } else {
      entity.constructor = metatype;
    }
  }

  const errors = await validate(entity, VALIDATOR_OPTIONS);
  if (errors.length > 0) {
    throw new BadRequestException(flattenValidationErrors(errors));
  }

  if (originalValue === undefined && (originalEntity as unknown) === '') {
    return originalValue as unknown as T;
  }
  return isPrimitive ? (originalEntity as T) : (entity as T);
}

function isPrimitiveValue(value: unknown): boolean {
  return ['number', 'boolean', 'string'].includes(typeof value);
}

/**
 * Removes prototype-pollution keys before the plain object is converted into
 * a class instance.
 */
function stripProtoKeys(value: unknown): void {
  if (value == null || typeof value !== 'object') {
    return;
  }
  if (BUILT_IN_TYPES.some((type) => value instanceof type)) {
    return;
  }

  const record = value as Record<string, unknown>;
  if (Array.isArray(record)) {
    record.forEach(stripProtoKeys);
    return;
  }

  const copy = record as Record<string, unknown | undefined>;
  Reflect.deleteProperty(copy, '__proto__');
  Reflect.deleteProperty(copy, 'prototype');
  if (
    copy.constructor !== undefined &&
    !BUILT_IN_TYPES.includes(copy.constructor as never)
  ) {
    Reflect.deleteProperty(copy, 'constructor');
  }
  for (const key in record) {
    stripProtoKeys(record[key]);
  }
}

function flattenValidationErrors(errors: ValidationError[]): string[] {
  return errors
    .flatMap((error) => mapChildrenToValidationErrors(error))
    .filter((error) => error.constraints !== undefined)
    .flatMap((error) =>
      Object.values(error.constraints as Record<string, string>),
    );
}

function mapChildrenToValidationErrors(
  error: ValidationError,
  parentPath?: string,
): ValidationError[] {
  if (!error.children || error.children.length === 0) {
    return [error];
  }

  const path = parentPath ? `${parentPath}.${error.property}` : error.property;
  const validationErrors: ValidationError[] = [];

  for (const item of error.children) {
    if (item.children && item.children.length > 0) {
      validationErrors.push(...mapChildrenToValidationErrors(item, path));
    }
    validationErrors.push(prependConstraintsWithParentProp(path, item));
  }

  return validationErrors;
}

function prependConstraintsWithParentProp(
  parentPath: string,
  error: ValidationError,
): ValidationError {
  const constraints: Record<string, string> = {};
  for (const key in error.constraints) {
    constraints[key] = `${parentPath}.${error.constraints[key]}`;
  }
  return { ...error, constraints };
}
