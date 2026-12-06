import type { MouseEvent } from "react";

const isPlainClick = (event: MouseEvent<Element>) =>
  event.button === 0 &&
  !event.metaKey &&
  !event.ctrlKey &&
  !event.shiftKey &&
  !event.altKey;

export const onPlainClick =
  (action: () => void) => (event: MouseEvent<Element>) => {
    if (!isPlainClick(event)) return;
    event.preventDefault();
    action();
  };
