import github from "@/assets/icons/github.svg";
import linkedin from "@/assets/icons/linkedin.svg";
import web from "@/assets/icons/web.svg";

const ICONS = { github, linkedin, web };

export type LinkIconName = keyof typeof ICONS;

export const LinkIcon = ({
  name,
  className,
}: {
  name: LinkIconName;
  className?: string;
}) => (
  <span
    aria-hidden
    style={{ maskImage: `url("${ICONS[name]}")` }}
    className={`inline-block shrink-0 bg-current mask-contain mask-center mask-no-repeat ${className ?? ""}`}
  />
);
