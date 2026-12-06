import { useSyncExternalStore } from "react";

const REFERENCE_SIZE_PX = 100;

let canvasContext: CanvasRenderingContext2D | null = null;
const getCanvasContext = () =>
  (canvasContext ??= document.createElement("canvas").getContext("2d"));

const subscribeToFonts = (onChange: () => void) => {
  document.fonts.addEventListener("loadingdone", onChange);
  return () => document.fonts.removeEventListener("loadingdone", onChange);
};

export const useTextMeasure = (fontWeight: number) => {
  useSyncExternalStore(subscribeToFonts, () => document.fonts.status);
  const family = getComputedStyle(document.body).fontFamily;

  return (text: string) => {
    const context = getCanvasContext();
    if (!context) return text.length * 0.5;
    context.font = `${fontWeight} ${REFERENCE_SIZE_PX}px ${family}`;
    return context.measureText(text).width / REFERENCE_SIZE_PX;
  };
};
