import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";
import { fieldClass } from "./Input";

export function Textarea({ className, ...props }: ComponentProps<"textarea">) {
  return (
    <textarea
      className={cn(
        fieldClass,
        "field-sizing-content min-h-20 py-2 leading-relaxed",
        className,
      )}
      {...props}
    />
  );
}
