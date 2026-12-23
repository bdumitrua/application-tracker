import { describe, expect, it } from "vitest";
import {
  inputFromDraft,
  mergeSavedVersion,
  type ResumeDraft,
} from "./resumeDraft";
import type { ResumeVersion } from "./types";

describe("inputFromDraft", () => {
  it("trims the fields and sends blank ones as null", () => {
    expect(
      inputFromDraft({
        name: " Backend ",
        url: "  ",
        text: "\nLine\n",
        note: "",
        files: [{ id: 4, name: "cv.pdf", size: 1 }],
      }),
    ).toEqual({
      name: "Backend",
      url: null,
      text: "Line",
      note: null,
      file_ids: [4],
    });
  });
});

describe("mergeSavedVersion", () => {
  const sent: ResumeDraft = {
    name: "Backend ",
    url: "",
    text: "Go",
    note: "добавил Go",
    files: [{ id: 1, name: "cv.pdf", size: 10 }],
  };
  const saved: ResumeVersion = {
    id: 8,
    number: 4,
    name: "Backend",
    url: null,
    text: "Go",
    note: "добавил Go",
    files: [{ id: 1, name: "cv.pdf", size: 10 }],
    created_at: "2026-12-20T10:00:00Z",
  };

  it("takes the server's copy and an empty note when nothing was typed since", () => {
    expect(mergeSavedVersion(sent, sent, saved)).toEqual({
      name: "Backend",
      url: "",
      text: "Go",
      note: "",
      files: saved.files,
    });
  });

  it("keeps what was typed or attached while the save was running", () => {
    const files = [...sent.files, { id: 2, name: "letter.pdf", size: 20 }];
    const current = { ...sent, text: "Go, SQL", files };
    expect(mergeSavedVersion(current, sent, saved)).toEqual({
      name: "Backend",
      url: "",
      text: "Go, SQL",
      note: "",
      files,
    });
  });
});
