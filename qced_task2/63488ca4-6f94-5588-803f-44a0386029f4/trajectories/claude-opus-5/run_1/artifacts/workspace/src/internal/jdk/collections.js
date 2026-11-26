/**
 * `java.util.Collections.unmodifiableSet`: a set whose mutators throw
 * `UnsupportedOperationException`.
 */

import { UnsupportedOperationException } from "./exceptions.js";

export function unmodifiableSet(items) {
  const set = new Set(items);
  const refuse = () => {
    throw new UnsupportedOperationException();
  };
  set.add = refuse;
  set.delete = refuse;
  set.clear = refuse;
  return Object.freeze(set);
}
