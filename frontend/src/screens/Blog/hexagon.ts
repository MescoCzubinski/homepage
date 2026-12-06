import { hexagonCorners } from "@/utils/hexagonCorners";

const CELL_RADIUS = 100;
const SQRT3 = Math.sqrt(3);
const CELL_WIDTH = 2 * CELL_RADIUS;
export const COLUMN_STEP_RATIO = 0.75;
export const COLUMN_STEP = CELL_WIDTH * COLUMN_STEP_RATIO;
const CELL_HEIGHT = SQRT3 * CELL_RADIUS;
const HEXAGON_RADIUS = 96;
export const OUTLINE_WIDTH = 2;

const TEXT_INSET = 7;
const CAP_HEIGHT = 0.7;
const DESCENDER = 0.25;

export const DATE_FONT_SIZE = 11;
export const TITLE_FONT_SIZE = 16;
export const TITLE_FONT_WEIGHT = 500;
const TITLE_LINE_HEIGHT = 1.2 * TITLE_FONT_SIZE;

const round = (n: number) => Math.round(n * 100) / 100;

export const hexagonPoints = (r = HEXAGON_RADIUS) =>
  hexagonCorners(2 * r, SQRT3 * r)
    .map(([x, y]) => `${round(x)},${round(y)}`)
    .join(" ");

export const DATE_BASELINE =
  (HEXAGON_RADIUS * SQRT3) / 2 - TEXT_INSET - DESCENDER * DATE_FONT_SIZE;

const TEXT_RADIUS = HEXAGON_RADIUS - (TEXT_INSET * 2) / SQRT3;
const TITLE_HALF_HEIGHT =
  DATE_BASELINE - CAP_HEIGHT * DATE_FONT_SIZE - TEXT_INSET;
export const MAX_TITLE_LINES = Math.floor(
  (2 * TITLE_HALF_HEIGHT) / TITLE_LINE_HEIGHT,
);

const lineBands = (count: number) =>
  Array.from({ length: count }, (_, line) => {
    const top = ((line * 2 - count) * TITLE_LINE_HEIGHT) / 2;
    return [top, top + TITLE_LINE_HEIGHT] as const;
  });

export const titleLineWidths = (count: number) =>
  lineBands(count).map(
    ([top, bottom]) =>
      2 * (TEXT_RADIUS - Math.max(Math.abs(top), Math.abs(bottom)) / SQRT3),
  );

export const titleBaselines = (count: number) =>
  lineBands(count).map(
    ([top]) => top + (TITLE_LINE_HEIGHT + CAP_HEIGHT * TITLE_FONT_SIZE) / 2,
  );

export type Cell = { x: number; y: number };

export type Box = { x: number; y: number; width: number; height: number };

export const ROWS = 3;

export const columnHeights = (columns: number, desktop: boolean) =>
  Array.from({ length: columns }, (_, column) =>
    desktop && column % 2 === 1 ? ROWS - 1 : ROWS,
  );

export const honeycomb = (columnHeights: readonly number[]): Cell[] =>
  columnHeights.flatMap((height, column) =>
    Array.from({ length: height }, (_, row) => ({
      x: CELL_WIDTH / 2 + column * COLUMN_STEP,
      y: CELL_HEIGHT / 2 + row * CELL_HEIGHT + (column % 2) * (CELL_HEIGHT / 2),
    })),
  );

export const boundingBox = (cells: readonly Cell[]): Box => {
  const xs = cells.map((cell) => cell.x);
  const ys = cells.map((cell) => cell.y);
  const x = Math.min(...xs) - CELL_WIDTH / 2;
  const y = Math.min(...ys) - CELL_HEIGHT / 2;
  return {
    x,
    y,
    width: Math.max(...xs) + CELL_WIDTH / 2 - x,
    height: Math.max(...ys) + CELL_HEIGHT / 2 - y,
  };
};

export const gridView = (
  grid: readonly Cell[],
  columns: number,
  total: number,
): { box: Box; scale: number } => {
  const step = columns * COLUMN_STEP;
  if (total > grid.length) {
    const full = boundingBox(grid);
    return {
      box: { ...full, x: full.x + (full.width - step) / 2, width: step },
      scale: 1,
    };
  }

  const box = boundingBox(grid.slice(0, total));
  return { box, scale: box.width / step };
};
