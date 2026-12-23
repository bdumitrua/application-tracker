import type {
  ActionProgress,
  ActionType,
  ContactChannel,
  Currency,
  FieldScope,
  InterviewFormat,
  InterviewStage,
  FieldType,
  MailingFormat,
  MailingSendMode,
  MailingSendStatus,
  MailingStatus,
  ScheduleType,
  StageColor,
  WorkFormat,
} from "./types";

export const WORK_FORMAT_LABELS: Record<WorkFormat, string> = {
  remote: "Удалённо",
  office: "Офис",
  hybrid: "Гибрид",
  unknown: "Непонятно",
};

export const CURRENCY_SYMBOLS: Record<Currency, string> = {
  RUB: "₽",
  USD: "$",
  EUR: "€",
};

export const FIELD_TYPE_LABELS: Record<FieldType, string> = {
  string: "Строка",
  text: "Текст",
  number: "Число",
  date: "Дата",
  url: "Ссылка",
  checkbox: "Чекбокс",
  radio: "Радио",
  select: "Выбор одного",
  multiselect: "Выбор нескольких",
};

export const STAGE_COLOR_LABELS: Record<StageColor, string> = {
  slate: "Серый",
  blue: "Синий",
  violet: "Фиолетовый",
  amber: "Жёлтый",
  emerald: "Зелёный",
  rose: "Красный",
  cyan: "Бирюзовый",
  orange: "Оранжевый",
};

/** Full class strings so Tailwind sees them at build time */
export const STAGE_COLOR_CLASSES: Record<
  StageColor,
  { dot: string; soft: string; text: string; border: string }
> = {
  slate: {
    dot: "bg-status-slate",
    soft: "bg-status-slate/12",
    text: "text-status-slate",
    border: "border-status-slate/40",
  },
  blue: {
    dot: "bg-status-blue",
    soft: "bg-status-blue/12",
    text: "text-status-blue",
    border: "border-status-blue/40",
  },
  violet: {
    dot: "bg-status-violet",
    soft: "bg-status-violet/12",
    text: "text-status-violet",
    border: "border-status-violet/40",
  },
  amber: {
    dot: "bg-status-amber",
    soft: "bg-status-amber/12",
    text: "text-status-amber",
    border: "border-status-amber/40",
  },
  emerald: {
    dot: "bg-status-emerald",
    soft: "bg-status-emerald/12",
    text: "text-status-emerald",
    border: "border-status-emerald/40",
  },
  rose: {
    dot: "bg-status-rose",
    soft: "bg-status-rose/12",
    text: "text-status-rose",
    border: "border-status-rose/40",
  },
  cyan: {
    dot: "bg-status-cyan",
    soft: "bg-status-cyan/12",
    text: "text-status-cyan",
    border: "border-status-cyan/40",
  },
  orange: {
    dot: "bg-status-orange",
    soft: "bg-status-orange/12",
    text: "text-status-orange",
    border: "border-status-orange/40",
  },
};

export const HIGHLIGHT_LABELS: Record<string, string> = {
  company: "Компания",
  job_title: "Должность",
  description: "Вакансия",
  notes: "Заметка",
  comments: "Комментарий",
  custom_fields: "Поле",
  name: "Название",
  website: "Сайт",
  country: "Страна",
  city: "Город",
  about: "О компании",
  contacts: "Контакт",
};

/** Words for the records a custom field belongs to */
export const FIELD_SCOPE_WORDS: Record<
  FieldScope,
  {
    title: string;
    description: string;
    inPlural: string;
    inOne: string;
    addTo: string;
  }
> = {
  application: {
    title: "Поля откликов",
    description:
      "Каталог полей, которые можно добавить к отклику. Порядок здесь — порядок в карточке.",
    inOne: "отклике",
    inPlural: "откликах",
    addTo: "Добавлять в новые отклики",
  },
  company: {
    title: "Поля компаний",
    description:
      "Каталог полей, которые можно добавить к компании. Порядок здесь — порядок на её странице.",
    inOne: "компании",
    inPlural: "компаниях",
    addTo: "Добавлять в новые компании",
  },
  action: {
    title: "Поля задач",
    description:
      "Каталог полей, которые можно добавить к задаче. Поле может относиться только к некоторым типам.",
    inOne: "задаче",
    inPlural: "задачах",
    addTo: "Добавлять в новые задачи",
  },
};

export const ACTION_TYPE_LABELS: Record<ActionType, string> = {
  interview: "Собеседование",
  test_task: "Тестовое задание",
  reach_out: "Связаться",
  follow_up: "Проверить ответ",
  other: "Другое",
};

/** The title a new action gets before the user edits it */
export const ACTION_TITLE_PREFIX: Record<ActionType, string> = {
  interview: "Собеседование",
  test_task: "Тестовое задание",
  reach_out: "Написать",
  follow_up: "Проверить ответ",
  other: "",
};

export const ACTION_PROGRESS_LABELS: Record<ActionProgress, string> = {
  planned: "Запланировано",
  in_progress: "В процессе",
  done: "Выполнено",
  cancelled: "Отменено",
};

export const INTERVIEW_FORMAT_LABELS: Record<InterviewFormat, string> = {
  online: "Онлайн",
  office: "Офис",
  phone: "Телефон",
};

export const INTERVIEW_STAGE_LABELS: Record<InterviewStage, string> = {
  screening: "HR-скрининг",
  technical: "Техническое",
  manager: "С руководителем",
  final: "Финальное",
  other: "Другое",
};

export const CONTACT_CHANNEL_LABELS: Record<ContactChannel, string> = {
  email: "Почта",
  telegram: "Telegram",
  linkedin: "LinkedIn",
  phone: "Звонок",
  other: "Другое",
};

/** Text and soft background per action type, full class strings for Tailwind */
export const ACTION_TYPE_CLASSES: Record<ActionType, string> = {
  interview: "bg-status-violet/15 text-status-violet",
  test_task: "bg-status-amber/15 text-status-amber",
  reach_out: "bg-status-blue/15 text-status-blue",
  follow_up: "bg-status-cyan/15 text-status-cyan",
  other: "bg-status-slate/15 text-status-slate",
};

export const MAILING_STATUS_LABELS: Record<MailingStatus, string> = {
  active: "Активна",
  paused: "На паузе",
  finished: "Завершена",
  archived: "В архиве",
};

export const MAILING_FORMAT_LABELS: Record<MailingFormat, string> = {
  plain: "Обычный текст",
  markdown: "Markdown",
  html: "HTML",
};

export const MAILING_SEND_MODE_LABELS: Record<MailingSendMode, string> = {
  text: "Только текст",
  files: "Только файлы",
  caption: "Текст подписью к файлам",
  separate: "Текст и файлы отдельно",
};

export const SCHEDULE_TYPE_LABELS: Record<ScheduleType, string> = {
  interval: "Каждые N дней",
  weekdays: "По дням недели",
  once: "Один раз",
};

export const MAILING_SEND_STATUS_LABELS: Record<MailingSendStatus, string> = {
  pending: "В очереди",
  sent: "Отправлено",
  failed: "Ошибка",
  skipped: "Пропущено",
};

export const MAILING_STATUS_COLORS: Record<MailingStatus, StageColor> = {
  active: "emerald",
  paused: "amber",
  finished: "slate",
  archived: "slate",
};

export const MAILING_SEND_STATUS_COLORS: Record<MailingSendStatus, StageColor> =
  {
    pending: "slate",
    sent: "emerald",
    failed: "rose",
    skipped: "amber",
  };
