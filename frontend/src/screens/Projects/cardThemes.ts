export type CardTheme = "light" | "dark";

const DARK_EVERY = 3;

export const themeAt = (index: number): CardTheme =>
  index % DARK_EVERY === 0 ? "dark" : "light";
