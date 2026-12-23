import { ArrowLeft } from "lucide-react";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useTelegramTopics } from "@/lib/mailingQueries";
import type { TelegramTopic } from "@/lib/types";
import { Button } from "../ui/Button";
import { StateMessage } from "../ui/StateMessage";

type Props = {
  peerId: string;
  isTaken: (topicId: number) => boolean;
  onBack: () => void;
  onPick: (topic: TelegramTopic) => void;
};

/** Open topics of a forum; a post goes into one of them */
export function TopicList({ peerId, isTaken, onBack, onPick }: Props) {
  const topics = useTelegramTopics(peerId);
  const error = blockingError(topics);

  return (
    <div className="flex flex-col gap-3">
      <div>
        <Button variant="ghost" size="sm" onClick={onBack}>
          <ArrowLeft />
          Все чаты
        </Button>
      </div>
      {error ? (
        <StateMessage
          kind="error"
          text={errorMessage(error)}
          onRetry={() => void topics.refetch()}
        />
      ) : !topics.data ? (
        <StateMessage kind="loading" />
      ) : topics.data.length === 0 ? (
        <p className="text-sm text-fg-subtle">Открытых тем нет.</p>
      ) : (
        <ul className="flex max-h-[60dvh] flex-col gap-1 overflow-y-auto">
          {topics.data.map((topic) => {
            const taken = isTaken(topic.id);
            return (
              <li key={topic.id}>
                <Button
                  variant="ghost"
                  disabled={taken}
                  onClick={() => onPick(topic)}
                  className="h-auto w-full justify-start py-2 text-left"
                >
                  <span className="min-w-0">
                    <span className="block truncate text-fg">
                      {topic.title}
                    </span>
                    {taken ? (
                      <span className="block text-xs font-normal text-fg-subtle">
                        Чат уже есть в рассылке
                      </span>
                    ) : null}
                  </span>
                </Button>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
