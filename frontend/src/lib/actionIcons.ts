import {
  CircleDot,
  ClipboardList,
  MailCheck,
  Send,
  Video,
  type LucideIcon,
} from "lucide-react";
import type { ActionType } from "./types";

export const ACTION_TYPE_ICONS: Record<ActionType, LucideIcon> = {
  interview: Video,
  test_task: ClipboardList,
  reach_out: Send,
  follow_up: MailCheck,
  other: CircleDot,
};
