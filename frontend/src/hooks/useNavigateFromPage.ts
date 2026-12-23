import { useEffect, useRef } from "react";
import { useNavigate, type NavigateOptions } from "react-router";

/**
 * `useNavigate` for the end of a request or an upload: does nothing once the
 * user has left the page that started it.
 */
export function useNavigateFromPage() {
  const navigate = useNavigate();
  const isOnPage = useRef(false);

  useEffect(() => {
    isOnPage.current = true;
    return () => {
      isOnPage.current = false;
    };
  }, []);

  return (to: string, options?: NavigateOptions) => {
    if (isOnPage.current) void navigate(to, options);
  };
}
