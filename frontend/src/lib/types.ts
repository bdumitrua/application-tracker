// Shapes of the backend API: .agents/memory/api.md

export const STAGE_COLORS = [
  "slate",
  "blue",
  "violet",
  "amber",
  "emerald",
  "rose",
  "cyan",
  "orange",
] as const;
export type StageColor = (typeof STAGE_COLORS)[number];

export const WORK_FORMATS = ["remote", "office", "hybrid", "unknown"] as const;
export type WorkFormat = (typeof WORK_FORMATS)[number];

export const CURRENCIES = ["RUB", "USD", "EUR"] as const;
export type Currency = (typeof CURRENCIES)[number];

export const FIELD_TYPES = [
  "string",
  "text",
  "number",
  "date",
  "url",
  "checkbox",
  "radio",
  "select",
  "multiselect",
] as const;
export type FieldType = (typeof FIELD_TYPES)[number];

export type Status = {
  id: number;
  name: string;
  color: StageColor;
  position: number;
  applications_count: number;
};

export type DictionaryItem = {
  id: number;
  name: string;
  position: number;
  applications_count: number;
};

export type FieldOption = {
  id: number;
  label: string;
  position: number;
  usage_count: number;
};

export const FIELD_SCOPES = ["application", "company", "action"] as const;
export type FieldScope = (typeof FIELD_SCOPES)[number];

export type CustomField = {
  id: number;
  name: string;
  type: FieldType;
  scope: FieldScope;
  /** scope "action" only: the types the field belongs to; empty = all */
  action_types: ActionType[];
  is_default: boolean;
  position: number;
  values_count: number;
  options: FieldOption[];
};

export type FieldValue = string | number | boolean | number[] | null;
export type FieldValues = Record<string, FieldValue>;

export type Resume = DictionaryItem & {
  archived: boolean;
  /** false once any application, a deleted one too, picked it */
  can_delete: boolean;
  current_version: { id: number; number: number; created_at: string };
};

export type ResumeFile = { id: number; name: string; size: number };

/** A read-only snapshot; every save makes a new one */
export type ResumeVersion = {
  id: number;
  number: number;
  name: string;
  url: string | null;
  text: string | null;
  note: string | null;
  files: ResumeFile[];
  created_at: string;
};

export type ResumeVersionInput = {
  name: string;
  url: string | null;
  text: string | null;
  note: string | null;
  file_ids: number[];
};

/** The version an application was sent with */
export type ApplicationResume = {
  id: number;
  version_id: number;
  version_number: number;
  version_created_at: string;
};

export type Dictionaries = {
  statuses: Status[];
  sources: DictionaryItem[];
  resumes: Resume[];
  custom_fields: CustomField[];
};

export type CompanyContact = {
  id: number;
  name: string;
  value: string | null;
  position: number;
};

/** The company as embedded in an application */
export type CompanyRef = {
  id: number;
  name: string;
  website: string | null;
  country: string | null;
  city: string | null;
};

export type ApplicationBase = {
  id: number;
  company_id: number;
  company: CompanyRef;
  job_title: string;
  vacancy_url: string | null;
  status_id: number;
  position: number;
  source_id: number | null;
  work_format: WorkFormat | null;
  salary_from: number | null;
  salary_to: number | null;
  salary_currency: Currency | null;
  applied_at: string | null;
  contact_ids: number[];
  resume_ids: number[];
  resumes: ApplicationResume[];
  field_values: FieldValues;
  comments_count: number;
  created_at: string;
  updated_at: string;
};

export type Highlight = Record<string, string[]>;

export type ApplicationListItem = ApplicationBase & {
  highlight: Highlight | null;
  next_action: NextAction | null;
};

export type CommentStatusMeta = {
  from_status_id: number | null;
  to_status_id: number | null;
  from_name: string | null;
  to_name: string | null;
};

export type Comment = {
  id: number;
  type: "comment" | "status_change";
  body: string | null;
  meta: CommentStatusMeta | null;
  created_at: string;
  updated_at: string;
};

export type Application = ApplicationBase & {
  company: CompanyRef & { contacts: CompanyContact[] };
  description: string | null;
  notes: string | null;
  comments: Comment[];
};

export type ApplicationInput = {
  company_id: number;
  job_title: string;
  status_id: number;
  vacancy_url: string | null;
  source_id: number | null;
  work_format: WorkFormat | null;
  salary_from: number | null;
  salary_to: number | null;
  salary_currency: Currency | null;
  applied_at: string | null;
  contact_ids: number[];
  description: string | null;
  notes: string | null;
  resume_ids: number[];
  field_values: FieldValues;
};

export type CompanyListItem = CompanyRef & {
  applications_count: number;
  comments_count: number;
  field_values: FieldValues;
  created_at: string;
  updated_at: string;
  highlight: Highlight | null;
};

export type CompanyApplication = {
  id: number;
  job_title: string;
  status_id: number;
  applied_at: string | null;
  updated_at: string;
};

export type Company = Omit<CompanyListItem, "highlight"> & {
  about: string | null;
  notes: string | null;
  contacts: CompanyContact[];
  comments: Comment[];
  applications: CompanyApplication[];
};

export type ContactInput = {
  id?: number;
  /** React key of a row in the form; never sent */
  key?: string;
  name: string;
  value: string | null;
};

export type CompanyInput = {
  name: string;
  website: string | null;
  country: string | null;
  city: string | null;
  about: string | null;
  notes: string | null;
  contacts: ContactInput[];
  field_values: FieldValues;
};

export type CompanyOptions = {
  companies: { id: number; name: string }[];
  countries: string[];
};

export type CustomFieldInput = {
  name: string;
  type: FieldType;
  /** read by the backend only on create */
  scope: FieldScope;
  is_default: boolean;
  action_types?: ActionType[];
  options: { id?: number; label: string }[];
};

export const ACTION_TYPES = [
  "interview",
  "test_task",
  "reach_out",
  "follow_up",
  "other",
] as const;
export type ActionType = (typeof ACTION_TYPES)[number];

export const ACTION_PROGRESSES = [
  "planned",
  "in_progress",
  "done",
  "cancelled",
] as const;
export type ActionProgress = (typeof ACTION_PROGRESSES)[number];

export const INTERVIEW_FORMATS = ["online", "office", "phone"] as const;
export type InterviewFormat = (typeof INTERVIEW_FORMATS)[number];

export const INTERVIEW_STAGES = [
  "screening",
  "technical",
  "manager",
  "final",
  "other",
] as const;
export type InterviewStage = (typeof INTERVIEW_STAGES)[number];

export const CONTACT_CHANNELS = [
  "email",
  "telegram",
  "linkedin",
  "phone",
  "other",
] as const;
export type ContactChannel = (typeof CONTACT_CHANNELS)[number];

/** Type-specific fields; an action carries only the keys of its type */
export type ActionDetails = {
  format?: InterviewFormat | null;
  location?: string | null;
  stage?: InterviewStage | null;
  outcome?: string | null;
  rating?: number | null;
  issued_on?: string | null;
  task_url?: string | null;
  task_text?: string | null;
  submit_to?: string | null;
  purpose?: string | null;
  channel?: ContactChannel | null;
  url?: string | null;
};

export const RECURRENCE_FREQUENCIES = ["daily", "weekly", "monthly"] as const;
export type RecurrenceFrequency = (typeof RECURRENCE_FREQUENCIES)[number];

export const RECURRENCE_ENDS = ["never", "until", "count"] as const;
export type RecurrenceEnd = (typeof RECURRENCE_ENDS)[number];

export type Recurrence = {
  frequency: RecurrenceFrequency;
  interval: number;
  /** 1 = Monday … 7 = Sunday; weekly only */
  weekdays: number[];
  ends: RecurrenceEnd;
  until: string | null;
  count: number | null;
  /** read-only: the number of this instance in the series */
  occurrence?: number;
};

export type Reminder = {
  id: number;
  offset_minutes: number | null;
  /** "Y-m-d H:i", local wall-clock */
  at: string | null;
  sent_at: string | null;
};

export type ReminderInput = {
  id?: number;
  /** React key of a row in the form; never sent */
  key?: string;
  offset_minutes: number | null;
  at: string | null;
};

export type ActionFile = { id: number; name: string; size: number };

export type Action = {
  id: number;
  type: ActionType;
  title: string;
  progress: ActionProgress;
  date: string | null;
  time: string | null;
  duration_minutes: number | null;
  details: ActionDetails;
  notes: string | null;
  recurrence: Recurrence | null;
  application: { id: number; job_title: string } | null;
  company: { id: number; name: string } | null;
  contact_ids: number[];
  reminders: Reminder[];
  field_values: FieldValues;
  files: ActionFile[];
  completed_at: string | null;
  created_at: string;
  updated_at: string;
};

export type ActionInput = {
  type: ActionType;
  title: string;
  progress: ActionProgress;
  application_id: number | null;
  company_id: number | null;
  date: string | null;
  time: string | null;
  duration_minutes: number | null;
  details: ActionDetails;
  notes: string | null;
  contact_ids: number[];
  reminders: ReminderInput[];
  recurrence: Recurrence | null;
  field_values: FieldValues;
};

export type ProjectedAction = {
  action_id: number;
  date: string;
  time: string | null;
  duration_minutes: number | null;
  type: ActionType;
  title: string;
  /** the company of the source action, which may be outside the shown range */
  company_id: number | null;
};

export type ActionCalendar = {
  actions: Action[];
  projected: ProjectedAction[];
};

export type ProgressResult = { action: Action; next: Action | null };

export type NextAction = {
  id: number;
  type: ActionType;
  date: string | null;
  time: string | null;
};

export type Settings = {
  timezone: string | null;
  all_day_reminder_time: string;
  default_reminders: Record<ActionType, number[]>;
  telegram_configured: boolean;
  /** the account's own chat: digits, a leading minus for a group */
  telegram_chat_id: string | null;
  mailing_jitter_minutes: number;
  mailing_pause_min_seconds: number;
  mailing_pause_max_seconds: number;
  mailing_daily_limit: number;
  mailing_error_threshold: number;
};

/** How carefully mailings send (MAIL-28); null is an emptied field, the server refuses it */
export type MailingLimits = Record<
  Extract<keyof Settings, `mailing_${string}`>,
  number | null
>;

export type SettingsInput = Partial<
  Omit<Settings, "telegram_configured" | keyof MailingLimits> & MailingLimits
>;

export const MAILING_STATUSES = [
  "active",
  "paused",
  "finished",
  "archived",
] as const;
export type MailingStatus = (typeof MAILING_STATUSES)[number];

export const MAILING_FORMATS = ["plain", "markdown", "html"] as const;
export type MailingFormat = (typeof MAILING_FORMATS)[number];

export const MAILING_SEND_MODES = [
  "text",
  "files",
  "caption",
  "separate",
] as const;
export type MailingSendMode = (typeof MAILING_SEND_MODES)[number];

export const SCHEDULE_TYPES = ["interval", "weekdays", "once"] as const;
export type ScheduleType = (typeof SCHEDULE_TYPES)[number];

export type MailingSendStatus = "pending" | "sent" | "failed" | "skipped";

/** Times are wall-clock in settings.timezone */
export type Schedule = {
  type: ScheduleType;
  /** interval: 1..365 */
  every_days: number | null;
  /** interval: "Y-m-d" of the first send */
  start_date: string | null;
  /** weekdays: 1 = Monday … 7 = Sunday */
  weekdays: number[];
  /** once: "Y-m-d" */
  date: string | null;
  /** "H:i" */
  time: string;
};

export type MailingFile = { id: number; name: string; size: number };

export type TelegramChatType = "channel" | "group" | "forum";

export type MailingChat = {
  id: number;
  /** Telegram peer id, int64 as a string */
  peer_id: string;
  title: string;
  type: TelegramChatType;
  username: string | null;
  topic_id: number | null;
  topic_title: string | null;
  own_schedule: Schedule | null;
  delete_previous: boolean;
  paused: boolean;
  paused_reason: "manual" | "errors" | null;
  consecutive_errors: number;
  last_sent_at: string | null;
  next_send_at: string | null;
};

export type Mailing = {
  id: number;
  name: string;
  status: MailingStatus;
  format: MailingFormat;
  send_mode: MailingSendMode;
  text: string;
  /** album order */
  files: MailingFile[];
  schedule: Schedule;
  chats: MailingChat[];
  next_send_at: string | null;
  last_sent_at: string | null;
  /** false once the log has rows */
  can_delete: boolean;
  created_at: string;
  updated_at: string;
};

export type MailingListItem = Pick<
  Mailing,
  | "id"
  | "name"
  | "status"
  | "next_send_at"
  | "last_sent_at"
  | "can_delete"
  | "created_at"
> & { chats_count: number };

export type MailingChatInput = {
  id?: number;
  peer_id: string;
  title: string;
  type: TelegramChatType;
  username: string | null;
  topic_id: number | null;
  topic_title: string | null;
  own_schedule: Schedule | null;
  delete_previous: boolean;
  paused: boolean;
};

export type MailingInput = {
  name: string;
  format: MailingFormat;
  send_mode: MailingSendMode;
  text: string;
  file_ids: number[];
  schedule: Schedule;
  chats: MailingChatRequest[];
};

/** `paused` is left out when the user did not change it: the server keeps its own */
export type MailingChatRequest = Omit<MailingChatInput, "paused"> & {
  paused?: boolean;
};

/** One row of a mailing's log, with a snapshot of what was sent */
export type MailingSend = {
  id: number;
  /** null once the chat was removed from the mailing */
  chat_id: number | null;
  chat_title: string;
  topic_title: string | null;
  planned_at: string;
  sent_at: string | null;
  status: MailingSendStatus;
  reason: string | null;
  warning: string | null;
  link: string | null;
  format: MailingFormat;
  text: string;
  file_names: string[];
};

export type EntityType =
  | "bold"
  | "italic"
  | "underline"
  | "strikethrough"
  | "code"
  | "pre"
  | "text_link"
  | "blockquote"
  | "spoiler";

/** Offsets and lengths in UTF-16 code units, as Telegram and JS strings count */
export type Entity = {
  type: EntityType;
  offset: number;
  length: number;
  url?: string;
  language?: string;
};

export type MailingPreview = {
  text: string;
  entities: Entity[];
  visible_length: number;
};

export type TelegramAccount = {
  connected: boolean;
  name: string | null;
  username: string | null;
};

export type TelegramDialog = {
  peer_id: string;
  title: string;
  type: TelegramChatType;
  username: string | null;
};

export type TelegramTopic = { id: number; title: string };

/** Page numbers of a paged list */
export type PageMeta = {
  current_page: number;
  last_page: number;
  per_page: number;
  total: number;
};

export type Page<T> = { data: T[]; meta: PageMeta };

export type User = {
  id: number;
  email: string;
};

export type LoginInput = {
  email: string;
  password: string;
};
