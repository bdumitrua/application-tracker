/**
 * Runs one send at a time: calls made while it is pending are dropped. A
 * mutation's `isPending` reaches the handlers only with the next render, too
 * late for a quickly repeated key.
 */
export function singleFlight(): (send: () => Promise<void>) => Promise<void> {
  let isRunning = false;
  return async (send) => {
    if (isRunning) return;
    isRunning = true;
    try {
      await send();
    } finally {
      isRunning = false;
    }
  };
}
