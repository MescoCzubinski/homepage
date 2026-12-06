import { ExternalLink } from "@/components/ExternalLink";
import { LinkIcon, type LinkIconName } from "@/components/LinkIcon";

const COPYRIGHT = `Copyright © ${new Date().getFullYear()} Mieszko Czubiński`;

const LINKS: { href: string; label: string; icon: LinkIconName }[] = [
  {
    href: "https://www.linkedin.com/in/mieszko-czubinski/",
    label: "LinkedIn",
    icon: "linkedin",
  },
  {
    href: "https://github.com/MescoCzubinski",
    label: "GitHub",
    icon: "github",
  },
];

const SocialLinks = () => (
  <ul className="flex items-center gap-1">
    {LINKS.map(({ href, label, icon }) => (
      <li key={label}>
        <ExternalLink
          href={href}
          title={label}
          className="flex p-2 transition-opacity duration-(--duration-fade) hover:opacity-60"
        >
          <LinkIcon name={icon} className="size-5" />
          <span className="sr-only">{label}</span>
        </ExternalLink>
      </li>
    ))}
  </ul>
);

export const Footer = ({ className }: { className: string }) => (
  <footer
    className={`flex items-center justify-between gap-4 p-4 text-sm ${className}`}
  >
    <p>{COPYRIGHT}</p>
    <SocialLinks />
  </footer>
);
