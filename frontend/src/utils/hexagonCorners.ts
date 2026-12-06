export type Point = readonly [x: number, y: number];

export const hexagonCorners = (
  width: number,
  height: number,
  pointyTop = false,
): Point[] => {
  const [w, h] = pointyTop ? [height, width] : [width, height];
  const corners: Point[] = [
    [-w / 2, 0],
    [-w / 4, -h / 2],
    [w / 4, -h / 2],
    [w / 2, 0],
    [w / 4, h / 2],
    [-w / 4, h / 2],
  ];
  return pointyTop ? corners.map(([x, y]) => [y, x]) : corners;
};
