const ELLIPSIS = "…";

const clip = (
  text: string,
  width: number,
  textWidth: (text: string) => number,
) => {
  let end = text.length;
  while (end > 0 && textWidth(`${text.slice(0, end)}${ELLIPSIS}`) > width)
    end--;
  return `${text.slice(0, end).trimEnd()}${ELLIPSIS}`;
};

export const wrapLines = (
  text: string,
  textWidth: (text: string) => number,
  lineWidths: (count: number) => number[],
  maxLines: number,
): string[] => {
  const words = text.split(/\s+/).filter(Boolean);
  for (let count = 1; ; count++) {
    const widths = lineWidths(count);
    const lines: string[] = [];
    let rest = words;
    for (const width of widths) {
      let taken = 0;
      while (
        taken < rest.length &&
        textWidth(rest.slice(0, taken + 1).join(" ")) <= width
      )
        taken++;
      if (taken === 0) break;
      lines.push(rest.slice(0, taken).join(" "));
      rest = rest.slice(taken);
    }
    if (rest.length === 0) return lines;
    if (count === maxLines) {
      const last = Math.min(lines.length, widths.length - 1);
      const tail = [...lines.slice(last), ...rest].join(" ");
      return [...lines.slice(0, last), clip(tail, widths[last], textWidth)];
    }
  }
};
