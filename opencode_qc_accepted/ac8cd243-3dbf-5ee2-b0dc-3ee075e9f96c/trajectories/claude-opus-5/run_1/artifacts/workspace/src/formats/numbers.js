/**
 * Float rendering that matches Rust.
 *
 * The three formats print floats the way their Rust crates do: TOML and RON use
 * the `Display`/`Debug` implementations of the standard library, YAML uses ryu.
 */

function shortestExponential(value, bits) {
  if (bits === 32) {
    for (let digits = 0; digits <= 8; digits += 1) {
      const candidate = value.toExponential(digits);
      if (Math.fround(Number(candidate)) === value) {
        return candidate;
      }
    }
  }
  return value.toExponential();
}

/** The shortest decimal digits of a float and its decimal exponent. */
function decompose(value, bits) {
  const text = shortestExponential(Math.abs(value), bits);
  const match = /^(\d)(?:\.(\d+))?e([+-]\d+)$/.exec(text);
  const digits = match[1] + (match[2] ?? '');
  const exponent = Number(match[3]);
  return { digits, pointPosition: exponent + 1 };
}

function withoutExponent(digits, pointPosition) {
  if (pointPosition <= 0) {
    return `0.${'0'.repeat(-pointPosition)}${digits}`;
  }
  if (pointPosition >= digits.length) {
    return digits + '0'.repeat(pointPosition - digits.length);
  }
  return `${digits.slice(0, pointPosition)}.${digits.slice(pointPosition)}`;
}

function withExponent(digits, pointPosition) {
  const rest = digits.slice(1);
  const mantissa = rest === '' ? digits : `${digits[0]}.${rest}`;
  return `${mantissa}e${pointPosition - 1}`;
}

/** A finite float as Rust's `Display` prints it: decimal, never an exponent. */
export function rustDisplayFloat(value, bits) {
  if (value === 0) {
    return Object.is(value, -0) ? '-0' : '0';
  }
  const sign = value < 0 ? '-' : '';
  const { digits, pointPosition } = decompose(value, bits);
  return sign + withoutExponent(digits, pointPosition);
}

/** A float as Rust's `Debug` prints it. */
export function rustDebugFloat(value, bits) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (!Number.isFinite(value)) {
    return value > 0 ? 'inf' : '-inf';
  }
  const sign = value < 0 || Object.is(value, -0) ? '-' : '';
  if (value === 0) {
    return `${sign}0.0`;
  }
  const magnitude = Math.abs(value);
  const { digits, pointPosition } = decompose(value, bits);
  if (magnitude >= 1e-4 && magnitude < 1e16) {
    const plain = withoutExponent(digits, pointPosition);
    return sign + (plain.includes('.') ? plain : `${plain}.0`);
  }
  return sign + withExponent(digits, pointPosition);
}

/** A finite float as ryu prints it, the format serde_yaml emits. */
export function ryuFloat(value, bits) {
  const sign = value < 0 || Object.is(value, -0) ? '-' : '';
  if (value === 0) {
    return `${sign}0.0`;
  }
  const { digits, pointPosition } = decompose(value, bits);
  const upperBound = bits === 32 ? 13 : 16;
  const lowerBound = bits === 32 ? -6 : -5;
  const exponent = pointPosition - digits.length;
  if (exponent >= 0 && pointPosition <= upperBound) {
    return `${sign}${withoutExponent(digits, pointPosition)}.0`;
  }
  if (pointPosition > 0 && pointPosition <= upperBound) {
    return sign + withoutExponent(digits, pointPosition);
  }
  if (pointPosition > lowerBound && pointPosition <= 0) {
    return sign + withoutExponent(digits, pointPosition);
  }
  return sign + withExponent(digits, pointPosition);
}

/** A float as the TOML and RON writers of the Rust crates print it. */
export function tomlFloat(value, bits) {
  if (Number.isNaN(value)) {
    return 'nan';
  }
  if (value === 0) {
    return Object.is(value, -0) ? '-0.0' : '0.0';
  }
  if (!Number.isFinite(value)) {
    return value > 0 ? 'inf' : '-inf';
  }
  const text = rustDisplayFloat(value, bits);
  return value % 1 === 0 ? `${text}.0` : text;
}
