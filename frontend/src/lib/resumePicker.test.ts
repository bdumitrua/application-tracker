import { describe, expect, it } from "vitest";
import { resumeOptions, sentResumes } from "./resumePicker";
import type { Resume } from "./types";

const resume = (id: number, name: string, archived: boolean): Resume => ({
  id,
  name,
  position: 0,
  applications_count: 0,
  archived,
  can_delete: true,
  current_version: {
    id: id * 10,
    number: 1,
    created_at: "2026-11-12T10:00:00+00:00",
  },
});

const resumes = [resume(1, "Backend", false), resume(2, "Frontend", true)];

describe("resumeOptions", () => {
  it("hides an archived resume that is not picked", () => {
    expect(resumeOptions(resumes, [])).toEqual([{ id: 1, label: "Backend" }]);
  });

  it("keeps a picked archived resume and marks it", () => {
    expect(resumeOptions(resumes, [2])).toEqual([
      { id: 1, label: "Backend" },
      { id: 2, label: "Frontend · в архиве" },
    ]);
  });
});

describe("sentResumes", () => {
  it("names each sent version and links to it", () => {
    expect(
      sentResumes(
        [
          {
            id: 2,
            version_id: 7,
            version_number: 3,
            version_created_at: "2026-11-12T10:00:00+00:00",
          },
        ],
        resumes,
        [2],
      ),
    ).toEqual([
      {
        id: 2,
        label: "Frontend · v3 от 12 нояб.",
        href: "/resumes/2?version=3",
      },
    ]);
  });

  it("skips a resume unpicked in the draft", () => {
    expect(
      sentResumes(
        [
          {
            id: 2,
            version_id: 7,
            version_number: 3,
            version_created_at: "2026-11-12T10:00:00+00:00",
          },
        ],
        resumes,
        [],
      ),
    ).toEqual([]);
  });
});
