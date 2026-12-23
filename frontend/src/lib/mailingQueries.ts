import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { api } from "./api";
import type {
  Mailing,
  MailingFile,
  MailingFormat,
  MailingInput,
  MailingListItem,
  MailingPreview,
  MailingSend,
  TelegramAccount,
  TelegramDialog,
  TelegramTopic,
} from "./types";

const mailingKeys = {
  list: ["mailings"] as const,
  one: (id: number) => ["mailing", id] as const,
  sends: (id: number) => ["mailing-sends", id] as const,
  account: ["telegram-account"] as const,
};

/** Pending log rows turn into sent ones within minutes: the log polls while it has any, an active card always */
const POLL_MS = 30_000;

function refresh(client: QueryClient, id: number): void {
  void client.invalidateQueries({ queryKey: mailingKeys.one(id) });
  void client.invalidateQueries({ queryKey: mailingKeys.list });
  void client.invalidateQueries({ queryKey: mailingKeys.sends(id) });
}

/** The answer to a write; a read that started before it is dropped, or the card would show the old mailing */
function storeMailing(client: QueryClient, mailing: Mailing): void {
  refresh(client, mailing.id);
  client.setQueryData(mailingKeys.one(mailing.id), mailing);
}

export function useTelegramAccount() {
  return useQuery({
    queryKey: mailingKeys.account,
    queryFn: () => api.get<TelegramAccount>("/telegram/account"),
    staleTime: 60_000,
  });
}

/** MAIL-9: chats the account may post to, loaded when the picker opens */
export function useTelegramDialogs(isEnabled: boolean) {
  return useQuery({
    queryKey: ["telegram-dialogs"],
    queryFn: () => api.get<TelegramDialog[]>("/telegram/dialogs"),
    enabled: isEnabled,
    staleTime: 60_000,
    retry: false,
  });
}

export function useTelegramTopics(peerId: string | null) {
  return useQuery({
    queryKey: ["telegram-topics", peerId],
    queryFn: () =>
      api.get<TelegramTopic[]>(
        `/telegram/dialogs/${encodeURIComponent(peerId ?? "")}/topics`,
      ),
    enabled: peerId !== null,
    staleTime: 60_000,
    retry: false,
  });
}

export function useMailings() {
  return useQuery({
    queryKey: mailingKeys.list,
    queryFn: () => api.get<MailingListItem[]>("/mailings"),
  });
}

export function useMailing(id: number) {
  return useQuery({
    queryKey: mailingKeys.one(id),
    queryFn: () => api.get<Mailing>(`/mailings/${id}`),
    // the server posts, and pauses a chat after errors, while the card is open
    refetchInterval: (query) =>
      query.state.data?.status === "active" ? POLL_MS : false,
  });
}

/** MAIL-25: the log, newest first, 50 rows a page */
export function useMailingSends(id: number, page: number) {
  return useQuery({
    queryKey: [...mailingKeys.sends(id), page],
    queryFn: () => api.getPage<MailingSend>(`/mailings/${id}/sends`, { page }),
    placeholderData: keepPreviousData,
    refetchInterval: (query) =>
      query.state.data?.data.some((send) => send.status === "pending")
        ? POLL_MS
        : false,
  });
}

/** MAIL-4: the text as Telegram will show it; a 422 is the answer, not a glitch */
export function useMailingPreview(format: MailingFormat, text: string) {
  return useQuery({
    queryKey: ["mailing-preview", format, text],
    queryFn: () =>
      api.post<MailingPreview>("/mailings/preview", { format, text }),
    enabled: text.trim() !== "",
    placeholderData: keepPreviousData,
    staleTime: Infinity,
    retry: false,
  });
}

/** POST for a new mailing, PUT (a full replace) for a saved one */
export function useSaveMailing(id: number | null) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: MailingInput) =>
      id === null
        ? api.post<Mailing>("/mailings", input)
        : api.put<Mailing>(`/mailings/${id}`, input),
    onSuccess: (mailing) => storeMailing(client, mailing),
  });
}

export function useMailingMutations(id: number) {
  const client = useQueryClient();
  const onSuccess = (mailing: Mailing) => storeMailing(client, mailing);
  const pause = useMutation({
    mutationFn: (isPaused: boolean) =>
      api.put<Mailing>(`/mailings/${id}/pause`, { paused: isPaused }),
    onSuccess,
  });
  const archive = useMutation({
    mutationFn: (isArchived: boolean) =>
      api.put<Mailing>(`/mailings/${id}/archive`, { archived: isArchived }),
    onSuccess,
  });
  const remove = useMutation({
    mutationFn: () => api.delete(`/mailings/${id}`),
    onSuccess: () => {
      client.removeQueries({ queryKey: mailingKeys.one(id) });
      void client.invalidateQueries({ queryKey: mailingKeys.list });
    },
  });
  const sendNow = useMutation({
    mutationFn: () =>
      api.post<{ queued: number }>(`/mailings/${id}/send-now`, {}),
    onSuccess: () => refresh(client, id),
  });
  const sendSelf = useMutation({
    mutationFn: () => api.post<void>(`/mailings/${id}/send-self`, {}),
  });
  return { pause, archive, remove, sendNow, sendSelf };
}

/** A file joins the mailing only when the mailing is saved */
export function useUploadMailingFile() {
  return useMutation({
    mutationFn: (file: File) => {
      const body = new FormData();
      body.append("file", file);
      return api.post<MailingFile>("/mailing-files", body);
    },
  });
}
