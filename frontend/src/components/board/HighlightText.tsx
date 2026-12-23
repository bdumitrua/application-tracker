import { splitHighlight } from "@/lib/highlight";

type Props = { fragment: string };

/** A search fragment with the matched words marked; rendered as text, no HTML */
export function HighlightText({ fragment }: Props) {
  return splitHighlight(fragment).map((part, index) =>
    part.isMatch ? (
      // parts of one static string: their order never changes
      <mark key={index} className="rounded-sm bg-mark/25 px-0.5 text-fg">
        {part.text}
      </mark>
    ) : (
      <span key={index}>{part.text}</span>
    ),
  );
}
