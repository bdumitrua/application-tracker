import { Link } from "react-router";

type Props = { href: string };

export function CancelLink({ href }: Props) {
  return (
    <Link to={href} className="text-sm text-fg-muted hover:text-fg">
      Отмена
    </Link>
  );
}
