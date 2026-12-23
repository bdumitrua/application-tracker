import { afterEach, expect, it } from "vitest";
import {
  forgetUnsavedChanges,
  hasUnsavedChanges,
  markUnsaved,
} from "./unsavedChanges";

afterEach(forgetUnsavedChanges);

it("knows about unsaved edits until their form takes the mark away", () => {
  expect(hasUnsavedChanges()).toBe(false);
  const unmark = markUnsaved();
  expect(hasUnsavedChanges()).toBe(true);
  unmark();
  expect(hasUnsavedChanges()).toBe(false);
});

it("still asks while another form is unsaved", () => {
  const unmark = markUnsaved();
  markUnsaved();
  unmark();
  unmark();
  expect(hasUnsavedChanges()).toBe(true);
});
