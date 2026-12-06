import type { ComponentProps, ReactNode } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";

type Direction = "left" | "right";

const ARROW_CLASS = "flex items-center gap-1 p-2";

const ArrowContent = ({
  direction,
  children,
}: {
  direction: Direction;
  children?: ReactNode;
}) => (
  <>
    {direction === "left" && (
      <ChevronLeft aria-hidden className="size-[1.1em]" />
    )}
    {children}
    {direction === "right" && (
      <ChevronRight aria-hidden className="size-[1.1em]" />
    )}
  </>
);

export const ArrowButton = ({
  direction,
  className,
  children,
  ...props
}: ComponentProps<"button"> & { direction: Direction }) => (
  <button
    type="button"
    className={`${ARROW_CLASS} ${className ?? ""}`}
    {...props}
  >
    <ArrowContent direction={direction}>{children}</ArrowContent>
  </button>
);

export const ArrowLink = ({
  direction,
  className,
  children,
  ...props
}: ComponentProps<"a"> & { direction: Direction }) => (
  <a className={`${ARROW_CLASS} ${className ?? ""}`} {...props}>
    <ArrowContent direction={direction}>{children}</ArrowContent>
  </a>
);
