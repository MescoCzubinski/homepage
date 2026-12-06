import { useEffect, useEffectEvent, useState, type CSSProperties } from "react";
import { useSuspenseQuery } from "@tanstack/react-query";
import { Pager } from "@/components/Pager";
import { projectsQuery } from "@/lib/api";
import { themeAt } from "@/screens/Projects/cardThemes";
import { ProjectCard } from "@/screens/Projects/ProjectCard";
import { useSwipe } from "@/hooks/useSwipe";

const AUTO_ADVANCE_DELAY_MS = 60 * 1000;
const STACK_PATTERN = 4;

const stackTransform = (depth: number) => {
  const n = ((depth - 1) % STACK_PATTERN) + 1;
  return `translate(var(--card-stack-x-${n}), calc(var(--card-stack-rise) * ${-(depth + 1)})) rotate(var(--card-stack-rotate-${n}))`;
};

type Step = -1 | 1;
type Side = "left" | "right";

export const ProjectStack = () => {
  const { data: projects } = useSuspenseQuery(projectsQuery);
  const count = projects.length;
  const [{ active, step, side }, setStack] = useState<{
    active: number;
    step: Step | null;
    side: Side;
  }>({ active: 0, step: null, side: "left" });
  const [paused, setPaused] = useState(false);

  const show = (next: Step, side: Side = "left") =>
    setStack((stack) => ({
      active: (stack.active + next + count) % count,
      step: next,
      side,
    }));
  const swipeHandlers = useSwipe((direction) => show(1, direction));

  const advance = useEffectEvent(() => show(1));
  useEffect(() => {
    if (paused) return;
    const timer = setTimeout(() => advance(), AUTO_ADVANCE_DELAY_MS);
    return () => clearTimeout(timer);
  }, [active, paused]);

  if (count === 0) return <p>No projects yet.</p>;

  return (
    <div
      onPointerEnter={() => setPaused(true)}
      onPointerLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={() => setPaused(false)}
      className="flex w-full flex-1 flex-col items-center justify-center gap-8"
    >
      <div
        {...swipeHandlers}
        style={
          {
            "--card-stack-rise": `min(var(--card-stack-step), var(--card-stack-spread) / ${count})`,
          } as CSSProperties
        }
        className="@container relative aspect-4/5 w-(--card-width) touch-pan-y max-md:aspect-auto max-md:min-h-(--card-min-height) max-md:flex-1"
      >
        {projects.map((project, index) => {
          const depth = (index - active + count) % count;
          const animation =
            step === 1 && depth === count - 1
              ? "animate-card-to-back"
              : step === -1 && depth === 0
                ? "animate-card-to-front"
                : "";
          return (
            <div
              key={project.id}
              inert={depth > 0}
              className={`absolute inset-0 transition-transform duration-(--duration-card) ease-(--ease-card) motion-reduce:animate-none motion-reduce:transition-none ${animation}`}
              style={
                {
                  zIndex: count - depth,
                  transform: depth > 0 ? stackTransform(depth) : undefined,
                  "--card-from": stackTransform(count - 1),
                  ...(side === "right" && {
                    "--card-throw": "var(--card-throw-right)",
                  }),
                } as CSSProperties
              }
            >
              <ProjectCard project={project} theme={themeAt(index)} />
            </div>
          );
        })}
      </div>
      <Pager
        label="Projects"
        noun="Project"
        current={active + 1}
        count={count}
        wrap
        onStep={(step) => show(step)}
      />
    </div>
  );
};
