import { useEffect, useRef, useState, type CSSProperties } from "react";
import { hexagonCorners } from "@/utils/hexagonCorners";

const hexagonPath = (cx: number, cy: number, width: number, height: number) =>
  `M${hexagonCorners(width, height, true)
    .map(([x, y]) => `${cx + x} ${cy + y}`)
    .join("L")}Z`;

const hexagonStyle = (el: HTMLElement): CSSProperties => {
  const dpr = window.devicePixelRatio;
  const styles = getComputedStyle(el);
  const targetWidth =
    Number.parseFloat(styles.getPropertyValue("--hexagon-width")) * dpr;
  const color = styles.getPropertyValue("--color-hexagon");

  const width = Math.round(el.clientWidth * dpr);
  const cols = Math.max(1, Math.round(width / targetWidth));
  const hexWidth = width / cols;

  const height = Math.round(Math.sqrt(3) * hexWidth);
  const r = height / 3;
  const line = Math.max(1, Math.round(dpr));

  const rows = [
    { cy: 0, shift: 0 },
    { cy: (3 * r) / 2, shift: 0.5 },
    { cy: 3 * r, shift: 0 },
  ];
  const d = rows
    .flatMap(({ cy, shift }) =>
      Array.from({ length: cols + 1 }, (_, i) =>
        hexagonPath((i + shift) * hexWidth, cy, hexWidth, 2 * r),
      ),
    )
    .join("");

  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}"><path d="${d}" style="fill:none;stroke:${color};stroke-width:${line}"/></svg>`;
  return {
    backgroundImage: `url("data:image/svg+xml,${encodeURIComponent(svg)}")`,
    backgroundSize: `${width / dpr}px ${height / dpr}px`,
  };
};

export const Background = () => {
  const ref = useRef<HTMLDivElement>(null);
  const [style, setStyle] = useState<CSSProperties>();

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const observer = new ResizeObserver(() => setStyle(hexagonStyle(el)));
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  return (
    <div
      ref={ref}
      aria-hidden
      className="pointer-events-none fixed inset-0 -z-10"
      style={style}
    />
  );
};
