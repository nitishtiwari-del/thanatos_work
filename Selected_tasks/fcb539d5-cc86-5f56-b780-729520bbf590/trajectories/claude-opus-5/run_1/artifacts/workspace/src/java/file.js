'use strict';

// The java.io.File path handling jHiccup uses to derive the control process log
// file name: normalization, getParent(), getName() and File(parent, child).

/** UnixFileSystem.normalize(): collapses and strips separators. */
function normalize(path) {
  let normalized = path.replace(/\/{2,}/g, '/');
  if (normalized.length > 1 && normalized.endsWith('/')) {
    normalized = normalized.substring(0, normalized.length - 1);
  }
  return normalized;
}

/** File.getParent() */
function parentOf(path) {
  const normalized = normalize(path);
  const index = normalized.lastIndexOf('/');
  if (index < 0) {
    return null;
  }
  if (index === 0) {
    return '/';
  }
  return normalized.substring(0, index);
}

/** File.getName() */
function nameOf(path) {
  const normalized = normalize(path);
  return normalized.substring(normalized.lastIndexOf('/') + 1);
}

/** new File(parent, child).getPath() */
function resolveFile(parent, child) {
  const normalizedChild = normalize(child);
  if (parent === null || parent === undefined) {
    return normalizedChild;
  }
  const normalizedParent = parent === '' ? '/' : normalize(parent);
  if (normalizedChild === '') {
    return normalizedParent;
  }
  if (normalizedChild.startsWith('/')) {
    return normalizedParent === '/' ? normalizedChild : normalizedParent + normalizedChild;
  }
  if (normalizedParent === '/') {
    return normalizedParent + normalizedChild;
  }
  return `${normalizedParent}/${normalizedChild}`;
}

module.exports = { normalize, parentOf, nameOf, resolveFile };
