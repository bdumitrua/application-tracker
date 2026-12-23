import { expect, it } from "vitest";
import { uploadAll } from "./uploads";

const file = (name: string) => new File(["x"], name);

it("returns the uploaded files in the picked order, whatever finished first", async () => {
  const finish: Record<string, () => void> = {};
  const result = uploadAll(
    [file("a"), file("b"), file("c")],
    ({ name }) =>
      new Promise<string>((resolve) => {
        finish[name] = () => resolve(`saved ${name}`);
      }),
  );
  finish.c?.();
  finish.a?.();
  finish.b?.();
  expect(await result).toEqual({
    uploaded: ["saved a", "saved b", "saved c"],
    failed: [],
  });
});

it("reports a failed file and keeps the rest", async () => {
  const broken = file("b");
  const error = new Error("too large");
  const result = await uploadAll([file("a"), broken, file("c")], (picked) =>
    picked === broken ? Promise.reject(error) : Promise.resolve(picked.name),
  );
  expect(result).toEqual({
    uploaded: ["a", "c"],
    failed: [{ file: broken, error }],
  });
});
