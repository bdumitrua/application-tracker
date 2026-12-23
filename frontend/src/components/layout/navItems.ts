import {
  Building2,
  CalendarCheck,
  FileUser,
  KanbanSquare,
  Plus,
  Send,
  Settings,
  Table2,
  type LucideIcon,
} from "lucide-react";

export type NavItem = {
  href: string;
  label: string;
  icon: LucideIcon;
  isAccent?: boolean;
  /** left out of the phone's bottom bar, which fits 7 items */
  isDesktopOnly?: boolean;
};

export const NAV_ITEMS: NavItem[] = [
  { href: "/board", label: "Доска", icon: KanbanSquare },
  // a wide table is hard to read on a phone; the board shows the same
  { href: "/table", label: "Таблица", icon: Table2, isDesktopOnly: true },
  { href: "/companies", label: "Компании", icon: Building2 },
  { href: "/actions", label: "Задачи", icon: CalendarCheck },
  { href: "/resumes", label: "Резюме", icon: FileUser },
  { href: "/mailings", label: "Рассылки", icon: Send },
  {
    href: "/applications/new",
    label: "Новый отклик",
    icon: Plus,
    isAccent: true,
  },
  { href: "/settings", label: "Настройки", icon: Settings },
];
