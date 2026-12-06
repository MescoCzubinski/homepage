import { ChevronDown, ChevronUp } from "lucide-react";
import type { PageLink } from "@/components/Header";
import { onPlainClick } from "@/utils/onPlainClick";

export const PageArrowLink = ({
  link,
  direction,
}: {
  link?: PageLink;
  direction: "up" | "down";
}) => {
  if (!link) return null;
  const Icon = direction === "up" ? ChevronUp : ChevronDown;
  return (
    <a
      href={link.href}
      onClick={onPlainClick(link.onOpen)}
      aria-label={`Go to ${link.label}`}
      title={link.label}
      className="flex self-center p-2 transition-opacity duration-(--duration-fade) hover:opacity-60 md:hidden"
    >
      <Icon aria-hidden className="size-6" />
    </a>
  );
};
