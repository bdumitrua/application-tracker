import { Link, Outlet, useLocation } from "react-router";
import { NAV_ITEMS } from "./navItems";
import { NavLink } from "./NavLink";
import { LogoutButton } from "./LogoutButton";
import { useTimezoneSetup } from "@/hooks/useTimezoneSetup";

const PHONE_NAV_ITEMS = NAV_ITEMS.filter((item) => !item.isDesktopOnly);

export function SignedInShell() {
  const { pathname } = useLocation();
  useTimezoneSetup();
  return (
    <div className="flex h-full">
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-56 flex-col overflow-y-auto border-r border-border bg-surface/60 px-3 py-4 md:flex">
        <Link to="/board" className="mb-6 flex items-center gap-2.5 px-2">
          <img src="/icon.svg" alt="" className="size-7" />
          <span className="text-[15px] font-semibold tracking-tight">
            Отклики
          </span>
        </Link>
        <nav className="flex flex-col gap-0.5">
          {NAV_ITEMS.map((item) => (
            <NavLink key={item.href} item={item} pathname={pathname} />
          ))}
        </nav>
        <LogoutButton className="mt-auto" />
      </aside>

      <div className="flex min-w-0 flex-1 flex-col pb-16 md:ml-56 md:pb-0">
        <Outlet />
      </div>

      <nav className="fixed inset-x-0 bottom-0 z-40 flex border-t border-border bg-surface/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden">
        {PHONE_NAV_ITEMS.map((item) => (
          <NavLink key={item.href} item={item} pathname={pathname} isCompact />
        ))}
      </nav>
    </div>
  );
}
