import { describe, expect, it } from "vitest";
import { applyFormat, entityTree, type EntityNode } from "./mailingText";
import type { Entity } from "./types";

/** The tree as a compact string: [type:children] */
function show(nodes: (EntityNode | string)[]): string {
  return nodes
    .map((node) =>
      typeof node === "string"
        ? node
        : `[${node.entity.type}:${show(node.children)}]`,
    )
    .join("");
}

const entity = (type: Entity["type"], offset: number, length: number) => ({
  type,
  offset,
  length,
});

describe("entityTree", () => {
  it("MAIL-4 returns plain text without entities", () => {
    expect(show(entityTree("Hello", []))).toBe("Hello");
  });

  it("MAIL-4 nests an entity inside another", () => {
    const text = "Опыт Laravel и Go";
    const tree = entityTree(text, [
      entity("italic", 13, 1),
      entity("bold", 0, 17),
    ]);
    expect(show(tree)).toBe("[bold:Опыт Laravel [italic:и] Go]");
  });

  it("MAIL-4 splits an entity that crosses the end of another", () => {
    const tree = entityTree("abcdef", [
      entity("bold", 0, 4),
      entity("italic", 2, 4),
    ]);
    expect(show(tree)).toBe("[bold:ab[italic:cd]][italic:ef]");
  });

  it("MAIL-4 counts offsets in UTF-16 units like Telegram", () => {
    const tree = entityTree("🚀 Go", [entity("bold", 3, 2)]);
    expect(show(tree)).toBe("🚀 [bold:Go]");
  });

  it("MAIL-4 keeps the link url on the node", () => {
    const [node] = entityTree("site", [
      { type: "text_link", offset: 0, length: 4, url: "https://a.b" },
    ]);
    expect(typeof node === "object" && node.entity.url).toBe("https://a.b");
  });
});

describe("applyFormat", () => {
  it("MAIL-4 wraps the selection in Markdown markers and keeps it selected", () => {
    expect(applyFormat("markdown", "bold", "say hi", 4, 6)).toEqual({
      text: "say **hi**",
      start: 6,
      end: 8,
    });
  });

  it("MAIL-4 wraps the selection in HTML tags", () => {
    expect(applyFormat("html", "spoiler", "a b", 2, 3)).toEqual({
      text: "a <tg-spoiler>b</tg-spoiler>",
      start: 14,
      end: 15,
    });
  });

  it("MAIL-4 makes a Markdown link and selects the url placeholder", () => {
    expect(applyFormat("markdown", "link", "cv", 0, 2)).toEqual({
      text: "[cv](https://)",
      start: 5,
      end: 13,
    });
  });

  it("MAIL-4 makes an HTML link and selects the url placeholder", () => {
    expect(applyFormat("html", "link", "cv", 0, 2)).toEqual({
      text: '<a href="https://">cv</a>',
      start: 9,
      end: 17,
    });
  });

  it("MAIL-4 quotes every selected line in Markdown", () => {
    expect(applyFormat("markdown", "quote", "x\none\ntwo", 2, 9)).toEqual({
      text: "x\n> one\n> two",
      start: 2,
      end: 13,
    });
  });

  it("MAIL-4 puts a Markdown code block on its own lines", () => {
    expect(applyFormat("markdown", "pre", "a", 0, 1)).toEqual({
      text: "```\na\n```",
      start: 4,
      end: 5,
    });
  });

  it("MAIL-4 leaves plain text unchanged", () => {
    expect(applyFormat("plain", "bold", "hi", 0, 2)).toEqual({
      text: "hi",
      start: 0,
      end: 2,
    });
  });
});
