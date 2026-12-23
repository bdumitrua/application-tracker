// A tiny toast store: any code can call toast.error(), <Toaster> renders it

export type ToastItem = { id: number; kind: "success" | "error"; text: string };

let items: ToastItem[] = [];
let nextId = 1;
const listeners = new Set<() => void>();

function emit(): void {
  listeners.forEach((listener) => listener());
}

function push(kind: ToastItem["kind"], text: string): void {
  const id = nextId++;
  items = [...items, { id, kind, text }].slice(-4);
  emit();
  setTimeout(() => dismissToast(id), kind === "error" ? 6000 : 3000);
}

export function dismissToast(id: number): void {
  items = items.filter((item) => item.id !== id);
  emit();
}

export function subscribeToasts(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function getToasts(): ToastItem[] {
  return items;
}

const empty: ToastItem[] = [];
export function getServerToasts(): ToastItem[] {
  return empty;
}

export const toast = {
  success: (text: string) => push("success", text),
  error: (text: string) => push("error", text),
};
