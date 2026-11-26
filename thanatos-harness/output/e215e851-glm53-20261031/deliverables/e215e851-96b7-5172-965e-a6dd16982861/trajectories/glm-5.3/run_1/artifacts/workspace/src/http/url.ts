/**
 * Path and query handling that reproduces the previous router's semantics:
 * percent-encoded characters that are not URI-reserved are decoded before
 * matching, reserved ones (such as `%2f` and `%3f`) are kept encoded in the
 * matched path and only decoded inside the captured parameter value.
 */

// Characters where decodeURIComponent(x) !== decodeURI(x).
function decodeComponentChar(
  highCharCode: number,
  lowCharCode: number,
): string | null {
  if (highCharCode === 50) {
    switch (lowCharCode) {
      case 51:
        return '#';
      case 52:
        return '$';
      case 53:
        return '%';
      case 54:
        return '&';
      case 66:
      case 98:
        return '+';
      case 67:
      case 99:
        return ',';
      case 70:
      case 102:
        return '/';
      default:
        return null;
    }
  }
  if (highCharCode === 51) {
    switch (lowCharCode) {
      case 65:
      case 97:
        return ':';
      case 66:
      case 98:
        return ';';
      case 68:
      case 100:
        return '=';
      case 70:
      case 102:
        return '?';
      default:
        return null;
    }
  }
  if (highCharCode === 52 && lowCharCode === 48) {
    return '@';
  }
  return null;
}

export function safeDecodeUri(path: string): {
  path: string;
  querystring: string;
  shouldDecodeParam: boolean;
} {
  let shouldDecode = false;
  let shouldDecodeParam = false;
  let querystring = '';
  let url = path;

  for (let i = 1; i < url.length; i++) {
    const charCode = url.charCodeAt(i);

    if (charCode === 37) {
      const highCharCode = url.charCodeAt(i + 1);
      const lowCharCode = url.charCodeAt(i + 2);
      const decoded = decodeComponentChar(highCharCode, lowCharCode);

      if (decoded === null) {
        shouldDecode = true;
      } else {
        shouldDecodeParam = true;
        // `%25` must be re-encoded once so a later decodeURI keeps it encoded.
        if (highCharCode === 50 && lowCharCode === 53) {
          shouldDecode = true;
          url = url.slice(0, i + 1) + '25' + url.slice(i + 1);
          i += 2;
        }
        i += 2;
      }
    } else if (charCode === 63 || charCode === 35) {
      querystring = url.slice(i + 1);
      url = url.slice(0, i);
      break;
    }
  }

  return {
    path: shouldDecode ? decodeURI(url) : url,
    querystring,
    shouldDecodeParam,
  };
}

export function safeDecodeUriComponent(uriComponent: string): string {
  const startIndex = uriComponent.indexOf('%');
  if (startIndex === -1) {
    return uriComponent;
  }

  let decoded = '';
  let lastIndex = startIndex;

  for (let i = startIndex; i < uriComponent.length; i++) {
    if (uriComponent.charCodeAt(i) !== 37) {
      continue;
    }
    const highCharCode = uriComponent.charCodeAt(i + 1);
    const lowCharCode = uriComponent.charCodeAt(i + 2);
    const decodedChar = decodeComponentChar(highCharCode, lowCharCode);
    decoded += uriComponent.slice(lastIndex, i) + (decodedChar ?? 'null');
    lastIndex = i + 3;
  }

  return (
    uriComponent.slice(0, startIndex) + decoded + uriComponent.slice(lastIndex)
  );
}
