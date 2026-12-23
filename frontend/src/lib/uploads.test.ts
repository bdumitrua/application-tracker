import { expect, it } from "vitest";
import { inTurn, uploadAll } from "./uploads";

const file = (name: string) => new File(["x"], name);
const settle = () => new Promise((resolve) => setTimeout(resolve));

/** An upload that ends when the test says so */
function manualUpload() {
  const started: string[] = [];
  const finish: Record<string, () => void> = {};
  const upload = ({ name }: File) => {
    started.push(name);
    return new Promise<string>((resolve) => {
      finish[name] = () => resolve(`saved ${name}`);
    });
  };
  return { started, finish, upload };
}

it("sends the files one after another, a second batch after the first", async () => {
  const { started, finish, upload } = manualUpload();
  const first = uploadAll([file("a"), file("b")], upload);
  const second = uploadAll([file("c")], upload);
  await settle();
  expect(started).toEqual(["a"]);
  finish.a?.();
  await settle();
  expect(started).toEqual(["a", "b"]);
  finish.b?.();
  await settle();
  expect(started).toEqual(["a", "b", "c"]);
  finish.c?.();
  expect(await first).toEqual({
    uploaded: ["saved a", "saved b"],
    failed: [],
  });
  expect(await second).toEqual({ uploaded: ["saved c"], failed: [] });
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

it("a failure reaches its own caller only", async () => {
  const failing = inTurn(() => Promise.reject(new Error("cut off")));
  const next = inTurn(() => Promise.resolve("saved"));
  await expect(failing).rejects.toThrow("cut off");
  await expect(next).resolves.toBe("saved");
});
