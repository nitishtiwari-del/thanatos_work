// Conversion of 24-bit colors to the xterm 256-color palette, as the
// `ansi_colours` crate does it.

const CUBE_LEVELS = [0, 95, 135, 175, 215, 255];
const CUBE_THRESHOLDS = {
  r: [38, 115, 155, 196, 235],
  g: [36, 116, 154, 195, 235],
  b: [35, 115, 155, 195, 235],
};
const CUBE_GREY_INDICES = [16, 59, 102, 145, 188, 231];

// Grey levels where a tie between two equally distant greys picks the lighter one.
const LIGHTER_ON_TIE = new Set([123, 143, 153, 163, 183, 193, 203, 223, 233]);

const GREYS = buildGreys();

function buildGreys() {
  const greys = CUBE_LEVELS.map((level, i) => ({ level, index: CUBE_GREY_INDICES[i] }));
  for (let i = 0; i < 24; i += 1) greys.push({ level: 8 + 10 * i, index: 232 + i });
  greys.sort((a, b) => a.level - b.level || a.index - b.index);
  return greys;
}

/** The luminance used to pick the closest grey. */
function luminance(r, g, b) {
  return Math.floor((3567664 * r + 11998547 * g + 1211005 * b + 2 ** 23) / 2 ** 24);
}

function levelIndex(value, thresholds) {
  let index = 0;
  for (const threshold of thresholds) {
    if (value >= threshold) index += 1;
  }
  return index;
}

function cubeCandidate(r, g, b) {
  const kr = levelIndex(r, CUBE_THRESHOLDS.r);
  const kg = levelIndex(g, CUBE_THRESHOLDS.g);
  const kb = levelIndex(b, CUBE_THRESHOLDS.b);
  return {
    index: 16 + 36 * kr + 6 * kg + kb,
    color: [CUBE_LEVELS[kr], CUBE_LEVELS[kg], CUBE_LEVELS[kb]],
  };
}

function greyCandidate(y) {
  let best = GREYS[0];
  let bestDistance = Math.abs(GREYS[0].level - y);
  for (const grey of GREYS.slice(1)) {
    const distance = Math.abs(grey.level - y);
    if (distance < bestDistance || (distance === bestDistance && LIGHTER_ON_TIE.has(y))) {
      best = grey;
      bestDistance = distance;
    }
  }
  return { index: best.index, color: [best.level, best.level, best.level] };
}

/** The weighted distance between two colors used to choose cube over grey. */
function distance([xr, xg, xb], [yr, yg, yb]) {
  return (
    (1024 + xr + yr) * (xr - yr) ** 2 +
    2048 * (xg - yg) ** 2 +
    (1534 - xr - yr) * (xb - yb) ** 2
  );
}

/** The index in the 256-color palette that best represents an RGB color. */
export function ansi256FromRgb(r, g, b) {
  const color = [r, g, b];
  const cube = cubeCandidate(r, g, b);
  const grey = greyCandidate(luminance(r, g, b));
  return distance(color, cube.color) < distance(color, grey.color) ? cube.index : grey.index;
}
