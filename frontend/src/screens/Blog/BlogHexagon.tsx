import type { BlogSummary } from "@/lib/api";
import { formatDate } from "@/utils/formatDate";
import {
  DATE_BASELINE,
  DATE_FONT_SIZE,
  hexagonPoints,
  MAX_TITLE_LINES,
  OUTLINE_WIDTH,
  TITLE_FONT_SIZE,
  TITLE_FONT_WEIGHT,
  titleBaselines,
  titleLineWidths,
} from "@/screens/Blog/hexagon";
import type { BlogLink } from "@/screens/Blog/useBlogRoute";
import { useTextMeasure } from "@/hooks/useTextMeasure";
import { wrapLines } from "@/utils/wrapLines";

export const BlogHexagon = ({
  post,
  x,
  y,
  link,
}: {
  post: BlogSummary;
  x: number;
  y: number;
  link: BlogLink;
}) => {
  const measure = useTextMeasure(TITLE_FONT_WEIGHT);
  const lines = wrapLines(
    post.title,
    (text) => measure(text) * TITLE_FONT_SIZE,
    titleLineWidths,
    MAX_TITLE_LINES,
  );
  const baselines = titleBaselines(lines.length);
  const date = formatDate(post.date);

  return (
    <a
      {...link}
      aria-label={`${post.title}, ${date}`}
      className="group outline-none"
    >
      <g transform={`translate(${x} ${y})`}>
        <polygon
          points={hexagonPoints()}
          strokeWidth={OUTLINE_WIDTH}
          className="fill-(--color-post) stroke-(--color-post-ink) transition-colors duration-(--duration-fade) group-hover:fill-(--color-post-ink) group-focus-visible:fill-(--color-post-ink)"
        />
        <g
          aria-hidden
          className="fill-(--color-post-ink) font-medium transition-colors duration-(--duration-fade) group-hover:fill-(--color-post) group-focus-visible:fill-(--color-post)"
        >
          <text fontSize={TITLE_FONT_SIZE} textAnchor="middle">
            {lines.map((line, index) => (
              <tspan key={index} x={0} y={baselines[index]}>
                {line}
              </tspan>
            ))}
          </text>
          <text y={DATE_BASELINE} fontSize={DATE_FONT_SIZE} textAnchor="middle">
            {date}
          </text>
        </g>
      </g>
    </a>
  );
};
