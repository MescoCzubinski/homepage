import { use, type ComponentProps, type ComponentType } from "react";
import type { ProfileIcon } from "@/lib/api";

type IconModule = { default: ComponentType<ComponentProps<"svg">> };

const ICONS_DIR = "/node_modules/@icons-pack/react-simple-icons/icons/";

const ICON_MODULES = import.meta.glob<IconModule>(
  "/node_modules/@icons-pack/react-simple-icons/icons/Si*.mjs",
);

const loading = new Map<string, Promise<IconModule>>();
const loadIcon = (path: string, load: () => Promise<IconModule>) => {
  let promise = loading.get(path);
  if (!promise) {
    promise = load();
    loading.set(path, promise);
  }
  return promise;
};

const simpleIconName = (slug: string) =>
  `Si${slug
    .split("_")
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join("")}`;

export const TechIcon = ({
  icon,
  className,
}: {
  icon: ProfileIcon;
  className: string;
}) => {
  const path = `${ICONS_DIR}${simpleIconName(icon.id)}.mjs`;
  const load = icon.id ? ICON_MODULES[path] : undefined;
  if (!load) return <span className="text-sm">{icon.name}</span>;
  const { default: Icon } = use(loadIcon(path, load));
  return <Icon role="img" className={className} />;
};
