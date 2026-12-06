import type { ComponentProps } from "react";

export const ExternalLink = ({
  children,
  ...props
}: Omit<ComponentProps<"a">, "target" | "rel">) => (
  <a target="_blank" rel="noreferrer" {...props}>
    {children}
    <span className="sr-only"> (opens in a new tab)</span>
  </a>
);
