import { MethodArgumentNotValidError } from '../exception/webExceptions.js';
import { bindString, JsonBindError } from '../web/json.js';
import { isNotBlank } from './validation.js';

/** Body of the refresh and logout requests: `refreshToken` is `@NotBlank`. */
export function readRefreshRequestDTO(json) {
  if (json.kind !== 'object') {
    throw new JsonBindError(
      `Cannot deserialize value of type \`murraco.dto.RefreshRequestDTO\` from ${json.kind}`,
    );
  }
  return {
    refreshToken: json.entries.has('refreshToken')
      ? bindString(json.entries.get('refreshToken'), 'refreshToken')
      : null,
  };
}

export function validateRefreshRequestDTO(request) {
  if (!isNotBlank(request.refreshToken)) {
    throw new MethodArgumentNotValidError('refreshToken', 'must not be blank');
  }
}
