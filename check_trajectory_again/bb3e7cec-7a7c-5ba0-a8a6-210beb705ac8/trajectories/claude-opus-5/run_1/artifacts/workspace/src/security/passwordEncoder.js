import bcrypt from 'bcryptjs';

/** `BCryptPasswordEncoder(12)`: bcrypt with a strength of 12, as in `WebSecurityConfig`. */
export class BCryptPasswordEncoder {
  #strength;

  constructor(strength = 12) {
    this.#strength = strength;
  }

  async encode(rawPassword) {
    return bcrypt.hash(rawPassword, this.#strength);
  }

  async matches(rawPassword, encodedPassword) {
    if (
      rawPassword === null ||
      rawPassword === undefined ||
      encodedPassword === null ||
      encodedPassword === undefined ||
      encodedPassword.length === 0
    ) {
      return false;
    }
    try {
      return await bcrypt.compare(rawPassword, encodedPassword);
    } catch {
      // An encoded password that is not a bcrypt hash never matches.
      return false;
    }
  }
}
