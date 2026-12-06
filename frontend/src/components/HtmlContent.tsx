// Backend Markdown leaves raw HTML out, so it's safe to insert
export const HtmlContent = ({
  html,
  className,
}: {
  html: string;
  className?: string;
}) => (
  <div
    className={`article-body ${className ?? ""}`}
    dangerouslySetInnerHTML={{ __html: html }}
  />
);
