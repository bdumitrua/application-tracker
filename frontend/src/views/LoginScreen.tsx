import { useSearchParams } from "react-router";
import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { Field } from "@/components/ui/Field";
import { Input } from "@/components/ui/Input";
import { ApiError, errorMessage } from "@/lib/api";
import { safeNext } from "@/lib/auth";
import { useLogin } from "@/lib/queries";

export function LoginScreen() {
  const [params] = useSearchParams();
  const next = safeNext(params.get("next"), window.location.origin);
  const login = useLogin();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const fieldErrors =
    login.error instanceof ApiError ? login.error.fieldErrors : {};
  const formError =
    login.error && Object.keys(fieldErrors).length === 0
      ? errorMessage(login.error)
      : null;

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    login.mutate(
      { email, password },
      // a full load: the hh import page reads its data from the hash on start
      { onSuccess: () => window.location.assign(next) },
    );
  }

  return (
    <main className="flex min-h-full items-center justify-center px-4 py-10">
      <form
        onSubmit={handleSubmit}
        className="flex w-full max-w-sm flex-col gap-4 rounded-xl border border-border bg-surface p-6"
      >
        <div className="flex items-center gap-2.5">
          <img src="/icon.svg" alt="" className="size-7" />
          <h1 className="text-lg font-semibold tracking-tight">
            Вход в Отклики
          </h1>
        </div>
        <Field label="Email" error={fieldErrors.email?.[0]}>
          <Input
            type="email"
            name="email"
            autoComplete="username"
            required
            autoFocus
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            aria-invalid={fieldErrors.email ? true : undefined}
          />
        </Field>
        <Field label="Пароль" error={fieldErrors.password?.[0]}>
          <Input
            type="password"
            name="password"
            autoComplete="current-password"
            required
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            aria-invalid={fieldErrors.password ? true : undefined}
          />
        </Field>
        {formError ? (
          <p role="alert" className="text-sm text-danger">
            {formError}
          </p>
        ) : null}
        <Button
          type="submit"
          variant="primary"
          disabled={login.isPending || login.isSuccess}
        >
          {login.isPending ? "Входим…" : "Войти"}
        </Button>
      </form>
    </main>
  );
}
