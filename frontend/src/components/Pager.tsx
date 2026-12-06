import { ArrowButton } from "@/components/Arrow";

export const Pager = ({
  label,
  noun,
  current,
  count,
  wrap = false,
  onStep,
}: {
  label: string;
  noun: string;
  current: number;
  count: number;
  wrap?: boolean;
  onStep: (step: -1 | 1) => void;
}) => (
  <nav aria-label={label} className="flex items-center gap-6 text-lg">
    <ArrowButton
      direction="left"
      aria-label={`Previous ${noun.toLowerCase()}`}
      disabled={!wrap && current === 1}
      onClick={() => onStep(-1)}
      className="disabled:opacity-40"
    />
    <p aria-live="polite">
      {noun} {current} of {count}
    </p>
    <ArrowButton
      direction="right"
      aria-label={`Next ${noun.toLowerCase()}`}
      disabled={!wrap && current === count}
      onClick={() => onStep(1)}
      className="disabled:opacity-40"
    />
  </nav>
);
