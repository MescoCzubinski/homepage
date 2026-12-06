import { ArrowLink } from "@/components/Arrow";
import { onPlainClick } from "@/utils/onPlainClick";

export type PageLink = { label: string; href: string; onOpen: () => void };

const SideLink = ({
  link,
  direction,
}: {
  link: PageLink;
  direction: "left" | "right";
}) => (
  <ArrowLink
    direction={direction}
    href={link.href}
    onClick={onPlainClick(link.onOpen)}
    className={`row-start-1 ${direction === "right" ? "col-start-3 justify-self-end" : "col-start-1 justify-self-start"}`}
  >
    {link.label}
  </ArrowLink>
);

export const Header = ({
  title,
  previous,
  next,
}: {
  title: string;
  previous?: PageLink;
  next?: PageLink;
}) => (
  <header className="px-6 py-5 max-md:hidden">
    <nav
      aria-label="Pages"
      className="grid grid-cols-[1fr_auto_1fr] items-center text-2xl"
    >
      {previous && <SideLink link={previous} direction="left" />}
      <p className="col-start-2 row-start-1 text-3xl font-bold">{title}</p>
      {next && <SideLink link={next} direction="right" />}
    </nav>
  </header>
);
