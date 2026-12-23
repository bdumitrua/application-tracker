import { expect, it } from "vitest";
import { followUrl, openSearchBox, sendText, typeText } from "./searchBox";

/** The box after "senior" was typed and sent, the URL not changed yet */
const sent = sendText(typeText(openSearchBox(""), "senior "), "senior ");

it("keeps the space before the next word when its own text comes back", () => {
  expect(sent.text).toBe("senior ");
  expect(sent.url).toBe("");
  expect(followUrl(sent, "senior")).toEqual({
    text: "senior ",
    url: "senior",
    sent: [],
  });
});

it("keeps the letters typed before the URL changed", () => {
  const box = followUrl(typeText(sent, "senior go"), "senior");
  expect(box.text).toBe("senior go");
});

it("knows its own texts when two are on their way", () => {
  const both = sendText(typeText(sent, "senior go"), "senior go");
  const first = followUrl(both, "senior");
  expect(first.text).toBe("senior go");
  expect(followUrl(first, "senior go").text).toBe("senior go");
  // the router may skip the first one
  expect(followUrl(both, "senior go")).toEqual({
    text: "senior go",
    url: "senior go",
    sent: [],
  });
});

it("shows a value from outside, also one the box sent earlier", () => {
  const settled = followUrl(sent, "senior");
  const reset = followUrl(settled, "");
  expect(reset.text).toBe("");
  expect(followUrl(reset, "senior").text).toBe("senior");
});

it("a value from outside wins over a text that never reached the URL", () => {
  const resent = sendText(followUrl(sent, "senior"), "senior");
  const reset = followUrl(resent, "");
  expect(reset.text).toBe("");
  expect(followUrl(reset, "senior").text).toBe("senior");
});
