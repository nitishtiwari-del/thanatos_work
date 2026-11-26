// Port of src/color.rs: color parsing and ANSI style generation, including the
// 8-bit conversion rule.

const HEX_DIGITS = /^[0-9a-fA-F]+$/;

const ANSI_3BIT = {
  'ansi:black': 30,
  'ansi:red': 31,
  'ansi:green': 32,
  'ansi:yellow': 33,
  'ansi:blue': 34,
  'ansi:magenta': 35,
  'ansi:cyan': 36,
  'ansi:white': 37,
  'ansi:bright_black': 90,
  'ansi:bright_red': 91,
  'ansi:bright_green': 92,
  'ansi:bright_yellow': 93,
  'ansi:bright_blue': 94,
  'ansi:bright_magenta': 95,
  'ansi:bright_cyan': 96,
  'ansi:bright_white': 97,
};

export const ColorType = { Foreground: 'Foreground', Background: 'Background' };

export class Color {
  // kind: 'Rgb' with r/g/b, or 'Ansi3Bit' with code.
  constructor(kind, r, g, b) {
    this.kind = kind;
    if (kind === 'Rgb') {
      this.r = r;
      this.g = g;
      this.b = b;
    } else {
      this.code = r;
    }
  }

  static rgb(r, g, b) {
    return new Color('Rgb', r, g, b);
  }

  static ansi3Bit(code) {
    return new Color('Ansi3Bit', code);
  }

  equals(other) {
    if (this.kind !== other.kind) {
      return false;
    }
    if (this.kind === 'Rgb') {
      return this.r === other.r && this.g === other.g && this.b === other.b;
    }
    return this.code === other.code;
  }

  // `Color::from_hex_str`: 6 characters RRGGBB or 3 characters RGB.
  static fromHexStr(hexStr) {
    const bytes = Buffer.from(hexStr, 'utf8');
    if (bytes.length === 6) {
      const r = parseHexByte(bytes.subarray(0, 2));
      const g = parseHexByte(bytes.subarray(2, 4));
      const b = parseHexByte(bytes.subarray(4, 6));
      if (r === null || g === null || b === null) {
        return { error: 'ColorParseError', value: hexStr };
      }
      return { value: Color.rgb(r, g, b) };
    }
    if (bytes.length === 3) {
      const r = parseHexByte(bytes.subarray(0, 1));
      const g = parseHexByte(bytes.subarray(1, 2));
      const b = parseHexByte(bytes.subarray(2, 3));
      if (r === null || g === null || b === null) {
        return { error: 'ColorParseError', value: hexStr };
      }
      return { value: Color.rgb((r << 4) + r, (g << 4) + g, (b << 4) + b) };
    }
    return { error: 'ColorParseError', value: hexStr };
  }

  // `Color::from_ansi_name`
  static fromAnsiName(s) {
    const code = ANSI_3BIT[s];
    if (code === undefined) {
      return { error: 'ColorParseError', value: s };
    }
    return { value: Color.ansi3Bit(code) };
  }

  // `impl FromStr for Color`: hex string or ANSI name.
  static fromStr(s) {
    const hex = Color.fromHexStr(s);
    if (hex.error === undefined) {
      return hex;
    }
    return Color.fromAnsiName(s);
  }

  // `Color::get_style`
  getStyle(colorType, colorMode) {
    if (this.kind === 'Rgb') {
      if (colorMode === 'BitDepth24') {
        const ctype = colorType === ColorType.Foreground ? '38' : '48';
        return `${ctype};2;${this.r};${this.g};${this.b}`;
      }
      const ctype = colorType === ColorType.Foreground ? '38' : '48';
      const code = ansi256FromRgb(this.r, this.g, this.b);
      return `${ctype};5;${code}`;
    }
    const bgAddition = colorType === ColorType.Background ? 10 : 0;
    return `${this.code + bgAddition}`;
  }
}

// `u8::from_str_radix(s, 16)`: an optional leading `+`, then hex digits.
function parseHexByte(bytes) {
  const s = bytes.toString('utf8');
  const body = s.startsWith('+') ? s.slice(1) : s;
  if (body.length === 0 || !HEX_DIGITS.test(body)) {
    return null;
  }
  const value = parseInt(body, 16);
  if (value > 255) {
    return null;
  }
  return value;
}

const CUBE_LEVELS = [0, 95, 135, 175, 215, 255];
const RED_THRESHOLDS = [38, 115, 155, 196, 235];
const GREEN_THRESHOLDS = [36, 116, 154, 195, 235];
const BLUE_THRESHOLDS = [35, 115, 155, 195, 235];

// The greys of the 256-color palette: the cube greys and the 24-step ramp.
const GREYS = [
  { index: 16, level: 0 },
  { index: 232, level: 8 },
  { index: 233, level: 18 },
  { index: 234, level: 28 },
  { index: 235, level: 38 },
  { index: 236, level: 48 },
  { index: 237, level: 58 },
  { index: 238, level: 68 },
  { index: 239, level: 78 },
  { index: 240, level: 88 },
  { index: 59, level: 95 },
  { index: 241, level: 98 },
  { index: 242, level: 108 },
  { index: 243, level: 118 },
  { index: 244, level: 128 },
  { index: 245, level: 138 },
  { index: 246, level: 148 },
  { index: 247, level: 158 },
  { index: 248, level: 168 },
  { index: 249, level: 178 },
  { index: 250, level: 188 },
  { index: 251, level: 198 },
  { index: 252, level: 208 },
  { index: 253, level: 218 },
  { index: 254, level: 228 },
  { index: 255, level: 238 },
  { index: 102, level: 135 },
  { index: 145, level: 175 },
  { index: 188, level: 215 },
  { index: 231, level: 255 },
];

// Distances where the lighter of two equally distant greys wins.
const LIGHTER_TIE_Y = new Set([123, 143, 153, 163, 183, 193, 203, 223, 233]);

// The conversion rule for 8-bit mode (see ansi_colours' `ansi256_from_rgb`).
export function ansi256FromRgb(r, g, b) {
  const y = Math.floor((3567664 * r + 11998547 * g + 1211005 * b + 8388608) / 16777216);

  const kr = countThresholds(r, RED_THRESHOLDS);
  const kg = countThresholds(g, GREEN_THRESHOLDS);
  const kb = countThresholds(b, BLUE_THRESHOLDS);
  const cubeIndex = 16 + 36 * kr + 6 * kg + kb;
  const cube = [CUBE_LEVELS[kr], CUBE_LEVELS[kg], CUBE_LEVELS[kb]];

  const grey = nearestGrey(y);
  const greyColor = [grey.level, grey.level, grey.level];

  const dCube = colorDistance([r, g, b], cube);
  const dGrey = colorDistance([r, g, b], greyColor);
  return dCube < dGrey ? cubeIndex : grey.index;
}

function countThresholds(value, thresholds) {
  let k = 0;
  for (const t of thresholds) {
    if (value >= t) {
      k += 1;
    }
  }
  return k;
}

function nearestGrey(y) {
  let best = null;
  let bestDist = null;
  for (const grey of GREYS) {
    const dist = Math.abs(grey.level - y);
    if (best === null || dist < bestDist ||
        (dist === bestDist && greyTieWinner(grey, best, y))) {
      best = grey;
      bestDist = dist;
    }
  }
  return best;
}

// On an equal distance the darker grey wins, except for the listed distances,
// where the lighter one wins; equal levels take the lower index.
function greyTieWinner(candidate, current, y) {
  if (candidate.level === current.level) {
    return candidate.index < current.index;
  }
  if (LIGHTER_TIE_Y.has(y)) {
    return candidate.level > current.level;
  }
  return candidate.level < current.level;
}

function colorDistance(x, y) {
  return (1024 + x[0] + y[0]) * (x[0] - y[0]) * (x[0] - y[0]) +
    2048 * (x[1] - y[1]) * (x[1] - y[1]) +
    (1534 - x[0] - y[0]) * (x[2] - y[2]) * (x[2] - y[2]);
}
