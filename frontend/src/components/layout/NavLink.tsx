import { Link } from "react-router";
import { cn } from "@/lib/cn";
import type { NavItem } from "./navItems";

type Props = { item: NavItem; pathname: string; isCompact?: boolean };

export function NavLink({ item, pathname, isCompact = false }: Props) {
  const isActive =
    pathname === item.href || pathname.startsWith(`${item.href}/`);
  const Icon = item.icon;

  if (isCompact) {
    return (
      <Link
        to={item.href}
        className={cn(
          "flex min-w-0 flex-1 flex-col items-center gap-1 px-0.5 py-2 text-[10px]",
          isActive ? "text-fg" : "text-fg-subtle",
        )}
      >
        <span
          className={cn(
            "flex size-7 items-center justify-center rounded-lg",
            item.isAccent && "bg-accent text-accent-fg",
          )}
        >
          <Icon className="size-[18px]" />
        </span>
        {item.isAccent ? "Добавить" : item.label}
      </Link>
    );
  }

  return (
    <Link
      to={item.href}
      className={cn(
        "flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm transition-colors",
        item.isAccent
          ? "mt-3 bg-accent font-medium text-accent-fg hover:bg-accent-hover"
          : isActive
            ? "bg-surface-3 text-fg"
            : "text-fg-muted hover:bg-surface-2 hover:text-fg",
      )}
    >
      <Icon className="size-4" />
      {item.label}
    </Link>
  );
}
