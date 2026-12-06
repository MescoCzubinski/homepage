import { ArrowUpRight } from "lucide-react";
import { ExternalLink } from "@/components/ExternalLink";
import { LinkIcon, type LinkIconName } from "@/components/LinkIcon";
import type { Project } from "@/lib/api";
import type { CardTheme } from "@/screens/Projects/cardThemes";

const THEME_CLASSES: Record<CardTheme, string> = {
  light:
    "border-(length:--card-border-width) border-(--color-card-border) bg-(--color-card-light) text-(--color-card-light-ink)",
  dark: "bg-(--color-card-dark) text-(--color-card-dark-ink)",
};

const CardLink = ({
  href,
  label,
  icon,
}: {
  href: string;
  label: string;
  icon: LinkIconName;
}) => (
  <ExternalLink
    href={href}
    className="inline-flex items-center gap-1.5 underline-offset-4 hover:underline"
  >
    <LinkIcon name={icon} className="size-[1.4em]" />
    {label}
    <ArrowUpRight aria-hidden className="size-[1.4em]" />
  </ExternalLink>
);

const breakCamelCase = (title: string) =>
  title
    .split(/(?<=[a-z0-9])(?=[A-Z])/)
    .flatMap((part, index) =>
      index === 0 ? [part] : [<wbr key={index} />, part],
    );

export const ProjectCard = ({
  project,
  theme,
}: {
  project: Project;
  theme: CardTheme;
}) => (
  <article
    className={`flex size-full flex-col overflow-hidden p-(--card-padding) shadow-(--shadow-card) ${THEME_CLASSES[theme]}`}
  >
    <div aria-hidden className="hex-rule" />
    <h3 className="mt-(--card-gap) text-(length:--card-title-size) leading-none font-semibold tracking-tight wrap-anywhere">
      {breakCamelCase(project.title)}
    </h3>
    {project.image && (
      <img
        src={project.image.url}
        alt={project.image.alt}
        decoding="async"
        className="mt-(--card-gap) min-h-0 w-full flex-1 object-contain"
      />
    )}
    <div className="mt-auto pt-(--card-gap)">
      {project.about && (
        <p className="text-(length:--card-body-size) leading-snug">
          {project.about}
        </p>
      )}
      <div className="mt-(--card-gap) flex gap-6 text-(length:--card-label-size) font-medium tracking-wider uppercase">
        <CardLink href={project.repoUrl} label="Repository" icon="github" />
        {project.previewUrl && (
          <CardLink href={project.previewUrl} label="Preview" icon="web" />
        )}
      </div>
    </div>
    <div aria-hidden className="mt-(--card-gap) hex-rule -scale-y-100" />
  </article>
);
