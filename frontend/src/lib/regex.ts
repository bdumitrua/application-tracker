// Every regular expression of the frontend lives here

/** A URL safe for href: http(s) or mailto only (blocks javascript: and data:) */
export const SAFE_URL = /^(https?:\/\/|mailto:)/i;

/** A field-values key of a filter in the page URL: cf.<fieldId> */
export const CUSTOM_FILTER_KEY = /^cf\.(\d+)$/;

/** Scheme and "www." at the start of a URL, cut for a short link text */
export const URL_PREFIX = /^https?:\/\/(www\.)?/i;

/** One trailing slash of a URL */
export const TRAILING_SLASH = /\/$/;

/** The vacancy id in an hh.ru vacancy URL: /vacancy/<id> */
export const HH_VACANCY_PATH = /\/vacancy\/(\d+)/;

/** The employer id in an hh.ru employer link: /employer/<id> */
export const HH_EMPLOYER_PATH = /\/employer\/(\d+)/;

/** An ISO 3166 alpha-2 country code: GE */
export const COUNTRY_CODE = /^[A-Z]{2}$/;

/** A run of whitespace, no-break spaces included, collapsed to one space */
export const WHITESPACE_RUN = /\s+/g;

/** Thousands separators inside a number: the spaces of "150 000" */
export const DIGIT_GROUP_SPACE = /(?<=\d)\s+(?=\d)/g;

/** Everything between the numbers of a salary text, to split on */
export const NON_DIGITS = /\D+/;

/** A salary text with only an upper bound: "до 5 000 €" */
export const SALARY_UP_TO = /^\s*до\s/i;

/** Currency marks of an hh.ru salary text */
export const RUB_MARK = /₽|руб/i;
export const USD_MARK = /\$|USD/;
export const EUR_MARK = /€|EUR/;

/** Work formats in the "Формат работы" line of an hh.ru vacancy */
export const REMOTE_WORK = /удал[её]нн?о/i;
export const HYBRID_WORK = /гибрид/i;
export const OFFICE_WORK = /на месте работодателя|офис/i;

/** The "@" a Telegram username may be typed with */
export const LEADING_AT = /^@/;
