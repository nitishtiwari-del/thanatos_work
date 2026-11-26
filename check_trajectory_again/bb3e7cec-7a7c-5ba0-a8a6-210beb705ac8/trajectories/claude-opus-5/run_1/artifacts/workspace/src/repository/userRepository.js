import { DataIntegrityViolationError } from '../exception/dataIntegrityViolationError.js';

/**
 * In-memory user store, standing in for the JPA repository over the in-memory database. It
 * starts empty on every start and keeps the characteristics the schema imposed:
 *
 *  - `id` comes from an identity column, so every insert *attempt* consumes a value — a row
 *    rejected by a constraint leaves a gap in the sequence;
 *  - `username` and `email` are unique and not null.
 */
export class UserRepository {
  #usersById = new Map();
  #identity = 0;

  existsByUsername(username) {
    return this.findByUsername(username) !== null;
  }

  findByUsername(username) {
    if (username === null || username === undefined) {
      return null;
    }
    for (const user of this.#usersById.values()) {
      if (user.username === username) {
        return user;
      }
    }
    return null;
  }

  /** Inserts a new user, or flushes changes to one already stored. */
  save(user) {
    if (user.id !== null && this.#usersById.has(user.id)) {
      this.#checkUnique(user);
      return user;
    }
    // The identity value is handed out by the database before its constraints are checked.
    user.id = ++this.#identity;
    this.#checkUnique(user);
    this.#usersById.set(user.id, user);
    return user;
  }

  deleteByUsername(username) {
    for (const [id, user] of this.#usersById) {
      if (user.username === username) {
        this.#usersById.delete(id);
      }
    }
  }

  #checkUnique(candidate) {
    for (const user of this.#usersById.values()) {
      if (user.id === candidate.id) {
        continue;
      }
      if (user.username === candidate.username) {
        throw new DataIntegrityViolationError('could not execute statement [Unique index or primary key violation: APP_USER(USERNAME)]');
      }
      if (user.email === candidate.email) {
        throw new DataIntegrityViolationError('could not execute statement [Unique index or primary key violation: APP_USER(EMAIL)]');
      }
    }
  }
}
