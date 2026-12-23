import type { Entity, MailingFormat } from "./types";

/** An entity with the text and entities inside it */
export type EntityNode = { entity: Entity; children: (EntityNode | string)[] };

const end = (entity: Entity) => entity.offset + entity.length;

/** Outer first: the earliest start, then the longest */
function byNesting(a: Entity, b: Entity): number {
  return a.offset - b.offset || b.length - a.length;
}

function build(
  text: string,
  from: number,
  to: number,
  entities: Entity[],
): (EntityNode | string)[] {
  const nodes: (EntityNode | string)[] = [];
  let rest = [...entities].sort(byNesting);
  let position = from;
  for (;;) {
    const [outer, ...others] = rest;
    if (!outer) break;
    if (outer.offset > position) {
      nodes.push(text.slice(position, outer.offset));
    }
    const inside: Entity[] = [];
    const after: Entity[] = [];
    for (const entity of others) {
      if (entity.offset >= end(outer)) {
        after.push(entity);
      } else if (end(entity) <= end(outer)) {
        inside.push(entity);
      } else {
        // crosses the outer end: the part inside nests, the part after follows
        inside.push({ ...entity, length: end(outer) - entity.offset });
        after.push({
          ...entity,
          offset: end(outer),
          length: end(entity) - end(outer),
        });
      }
    }
    nodes.push({
      entity: outer,
      children: build(text, outer.offset, end(outer), inside),
    });
    position = end(outer);
    rest = after.sort(byNesting);
  }
  if (position < to) nodes.push(text.slice(position, to));
  return nodes;
}

/**
 * MAIL-4: the preview's text as nested entities. Offsets are UTF-16 units,
 * the same as JS string indexes, so slicing needs no conversion.
 */
export function entityTree(
  text: string,
  entities: Entity[],
): (EntityNode | string)[] {
  const valid = entities.filter(
    (entity) =>
      entity.length > 0 && entity.offset >= 0 && end(entity) <= text.length,
  );
  return build(text, 0, text.length, valid);
}

export type FormatKind =
  | "bold"
  | "italic"
  | "underline"
  | "strikethrough"
  | "code"
  | "pre"
  | "link"
  | "quote"
  | "spoiler";

export type Edit = { text: string; start: number; end: number };

const URL_PLACEHOLDER = "https://";

/** Markers around the selection in the agreed Markdown dialect and in Telegram HTML */
const WRAPS: Record<
  "markdown" | "html",
  Record<Exclude<FormatKind, "link" | "quote">, [string, string]>
> = {
  markdown: {
    bold: ["**", "**"],
    italic: ["*", "*"],
    underline: ["__", "__"],
    strikethrough: ["~~", "~~"],
    code: ["`", "`"],
    pre: ["```\n", "\n```"],
    spoiler: ["||", "||"],
  },
  html: {
    bold: ["<b>", "</b>"],
    italic: ["<i>", "</i>"],
    underline: ["<u>", "</u>"],
    strikethrough: ["<s>", "</s>"],
    code: ["<code>", "</code>"],
    pre: ["<pre>", "</pre>"],
    spoiler: ["<tg-spoiler>", "</tg-spoiler>"],
  },
};

function wrap(
  text: string,
  start: number,
  stop: number,
  [open, close]: [string, string],
): Edit {
  return {
    text:
      text.slice(0, start) +
      open +
      text.slice(start, stop) +
      close +
      text.slice(stop),
    start: start + open.length,
    end: stop + open.length,
  };
}

/** A link around the selection with the url placeholder selected for typing */
function link(
  format: "markdown" | "html",
  text: string,
  start: number,
  stop: number,
): Edit {
  const label = text.slice(start, stop);
  const [head, tail] =
    format === "markdown"
      ? [`[${label}](`, ")"]
      : ['<a href="', `">${label}</a>`];
  return {
    text:
      text.slice(0, start) + head + URL_PLACEHOLDER + tail + text.slice(stop),
    start: start + head.length,
    end: start + head.length + URL_PLACEHOLDER.length,
  };
}

/** Markdown quotes every line of the selection, from its line's start */
function quoteLines(text: string, start: number, stop: number): Edit {
  const lineStart = text.lastIndexOf("\n", start - 1) + 1;
  const quoted = text
    .slice(lineStart, stop)
    .split("\n")
    .map((line) => `> ${line}`)
    .join("\n");
  return {
    text: text.slice(0, lineStart) + quoted + text.slice(stop),
    start: lineStart,
    end: lineStart + quoted.length,
  };
}

/** MAIL-4: the toolbar's edit of the text; plain text has no markup */
export function applyFormat(
  format: MailingFormat,
  kind: FormatKind,
  text: string,
  start: number,
  stop: number,
): Edit {
  if (format === "plain") return { text, start, end: stop };
  if (kind === "link") return link(format, text, start, stop);
  if (kind === "quote") {
    return format === "markdown"
      ? quoteLines(text, start, stop)
      : wrap(text, start, stop, ["<blockquote>", "</blockquote>"]);
  }
  const markers = WRAPS[format][kind];
  // a Markdown code block starts on its own line
  if (
    format === "markdown" &&
    kind === "pre" &&
    start > 0 &&
    text[start - 1] !== "\n"
  ) {
    return wrap(text, start, stop, [`\n${markers[0]}`, markers[1]]);
  }
  return wrap(text, start, stop, markers);
}
