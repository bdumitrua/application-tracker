import { Button } from "@/components/ui/Button";

/** Shown by the error boundary of a route */
export function ErrorScreen() {
  // a full load: after an update the old page may ask for chunks that are gone
  const handleRetry = () => window.location.reload();

  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 p-8 text-center">
      <p className="text-base font-medium">Страница не загрузилась</p>
      <p className="text-sm text-fg-muted">
        Произошла ошибка в интерфейсе. Попробуйте ещё раз.
      </p>
      <Button onClick={handleRetry}>Повторить</Button>
    </div>
  );
}
