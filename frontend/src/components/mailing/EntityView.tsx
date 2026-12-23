import type { ReactNode } from "react";
import { safeHref } from "@/lib/format";
import type { EntityNode } from "@/lib/mailingText";

type Props = { nodes: (EntityNode | string)[] };

function wrapped(node: EntityNode, children: ReactNode): ReactNode {
  const { entity } = node;
  switch (entity.type) {
    case "bold":
      return <strong className="font-semibold">{children}</strong>;
    case "italic":
      return <em>{children}</em>;
    case "underline":
      return <u>{children}</u>;
    case "strikethrough":
      return <s>{children}</s>;
    case "code":
      return (
        <code className="rounded bg-surface-3 px-1 font-mono">{children}</code>
      );
    case "pre":
      return (
        <pre className="my-1 overflow-x-auto rounded-lg bg-surface-3 p-2 font-mono text-xs">
          {children}
        </pre>
      );
    case "blockquote":
      return (
        <blockquote className="my-1 border-l-2 border-accent pl-2">
          {children}
        </blockquote>
      );
    case "spoiler":
      return (
        <span className="rounded bg-fg-subtle/20 blur-xs transition hover:blur-none">
          {children}
        </span>
      );
    case "text_link": {
      const href = safeHref(entity.url);
      return href ? (
        <a
          href={href}
          target="_blank"
          rel="noopener noreferrer"
          className="text-accent hover:underline"
        >
          {children}
        </a>
      ) : (
        <span className="text-accent">{children}</span>
      );
    }
  }
}

/** MAIL-4: Telegram's entities as markup; text stays text, never HTML */
export function EntityView({ nodes }: Props) {
  return nodes.map((node, index) =>
    typeof node === "string" ? (
      node
    ) : (
      // the tree is rebuilt from scratch for every preview: positions are its identity
      <span key={`${node.entity.offset}-${index}`}>
        {wrapped(node, <EntityView nodes={node.children} />)}
      </span>
    ),
  );
}
