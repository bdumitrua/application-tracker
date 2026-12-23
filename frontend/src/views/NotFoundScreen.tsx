import { Link } from "react-router";

export function NotFoundScreen() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 p-8 text-center">
      <p className="text-base font-medium">Такой страницы нет</p>
      <Link to="/board" className="text-sm text-accent hover:underline">
        На доску
      </Link>
    </div>
  );
}
