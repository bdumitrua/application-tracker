import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query";
import { api } from "./api";
import { applyMove, placeOf, type MoveTarget } from "./board";
import {
  companyApiQuery,
  type CompanyFilters,
  type CompanySort,
} from "./companyFilters";
import { toApiQuery, type Filters, type Sort } from "./filters";
import { forgetUnsavedChanges } from "./unsavedChanges";
import type { HhImportInput } from "./hhImport";
import type {
  Action,
  LoginInput,
  User,
  ActionCalendar,
  ActionFile,
  ActionInput,
  ActionProgress,
  Application,
  ApplicationInput,
  ApplicationListItem,
  Comment,
  Company,
  CompanyInput,
  CompanyListItem,
  CompanyOptions,
  CustomField,
  CustomFieldInput,
  Dictionaries,
  DictionaryItem,
  ProgressResult,
  ResumeFile,
  ResumeVersion,
  ResumeVersionInput,
  Resume,
  Settings,
  SettingsInput,
  StageColor,
  Status,
} from "./types";

export const keys = {
  dictionaries: ["dictionaries"] as const,
  applications: ["applications"] as const,
  application: (id: number) => ["application", id] as const,
  companies: ["companies"] as const,
  companyOptions: ["company-options"] as const,
  company: (id: number) => ["company", id] as const,
  actions: ["actions"] as const,
  action: (id: number) => ["action", id] as const,
  settings: ["settings"] as const,
  resumeVersions: (id: number) => ["resume-versions", id] as const,
};

/** Any change can show in lists, counters and search of both entities */
function invalidateAll(client: QueryClient): void {
  void client.invalidateQueries({ queryKey: keys.applications });
  void client.invalidateQueries({ queryKey: keys.dictionaries });
  void client.invalidateQueries({ queryKey: keys.companies });
  void client.invalidateQueries({ queryKey: keys.companyOptions });
  // detail pages show each other: a company lists its applications and back
  void client.invalidateQueries({ queryKey: ["company"] });
  void client.invalidateQueries({ queryKey: ["application"] });
  void client.invalidateQueries({ queryKey: keys.actions });
  void client.invalidateQueries({ queryKey: ["action"] });
}

/** The answer to a write is the current record: an editor may open over it without another request */
function storeRecord<T>(
  client: QueryClient,
  queryKey: readonly unknown[],
  record: T,
): void {
  invalidateAll(client);
  client.setQueryData<T>(queryKey, record);
}

export function useDictionaries() {
  return useQuery({
    queryKey: keys.dictionaries,
    queryFn: () => api.get<Dictionaries>("/dictionaries"),
    staleTime: 60_000,
  });
}

export function useApplications(filters: Filters, sort: Sort) {
  const query = toApiQuery(filters, sort);
  return useQuery({
    queryKey: [...keys.applications, query],
    queryFn: () => api.get<ApplicationListItem[]>("/applications", query),
    placeholderData: keepPreviousData,
  });
}

export function useApplication(id: number) {
  return useQuery({
    queryKey: keys.application(id),
    queryFn: () => api.get<Application>(`/applications/${id}`),
  });
}

export function useSaveApplication(id: number | null) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: ApplicationInput) =>
      id === null
        ? api.post<Application>("/applications", input)
        : api.put<Application>(`/applications/${id}`, input),
    onSuccess: (application) =>
      storeRecord(client, keys.application(application.id), application),
  });
}

export function useDeleteApplication() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => api.delete(`/applications/${id}`),
    onSuccess: (_, id) => {
      client.removeQueries({ queryKey: keys.application(id) });
      invalidateAll(client);
    },
  });
}

const MOVE_KEY = ["move-application"];

export function useMoveApplication() {
  const client = useQueryClient();
  const moveInLists = (move: MoveTarget & { id: number }) =>
    client.setQueriesData<ApplicationListItem[]>(
      { queryKey: keys.applications },
      (list) => list && applyMove(list, move),
    );
  return useMutation({
    mutationKey: MOVE_KEY,
    mutationFn: ({ id, statusId, serverIndex }: MoveTarget & { id: number }) =>
      api.patch<ApplicationListItem>(`/applications/${id}/move`, {
        status_id: statusId,
        position: serverIndex,
      }),
    onMutate: async (move) => {
      await client.cancelQueries({ queryKey: keys.applications });
      const from = client
        .getQueriesData<ApplicationListItem[]>({ queryKey: keys.applications })
        .map(([, list]) => list && placeOf(list, move.id))
        .find(Boolean);
      moveInLists(move);
      return from;
    },
    onError: (_, { id }, from) => {
      if (from) moveInLists({ id, ...from });
    },
    onSettled: (_, __, { id }) => {
      void client.invalidateQueries({ queryKey: keys.application(id) });
      // a list read while another move is on its way would throw that card back
      if (client.isMutating({ mutationKey: MOVE_KEY }) === 1)
        invalidateAll(client);
    },
  });
}

export type CommentOwner = { kind: "application" | "company"; id: number };

const OWNER_PATH = { application: "applications", company: "companies" };

export function useCommentMutations(owner: CommentOwner) {
  const client = useQueryClient();
  const refresh = () => {
    void client.invalidateQueries({ queryKey: [owner.kind, owner.id] });
    void client.invalidateQueries({
      queryKey:
        owner.kind === "application" ? keys.applications : keys.companies,
    });
  };
  const add = useMutation({
    mutationFn: (body: string) =>
      api.post<Comment>(`/${OWNER_PATH[owner.kind]}/${owner.id}/comments`, {
        body,
      }),
    onSuccess: refresh,
  });
  const update = useMutation({
    mutationFn: ({ id, body }: { id: number; body: string }) =>
      api.put<Comment>(`/comments/${id}`, { body }),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: (id: number) => api.delete(`/comments/${id}`),
    onSuccess: refresh,
  });
  return { add, update, remove };
}

/** URL path of each dictionary: statuses are /stages (.agents/memory/api.md, "URL naming") */
export type DictionaryKind = "stages" | "sources" | "custom-fields";

export type DictionaryPayload = {
  stages: { name: string; color: StageColor };
  sources: { name: string };
  "custom-fields": CustomFieldInput;
};

const DICTIONARY_LIST = {
  stages: "statuses",
  sources: "sources",
  "custom-fields": "custom_fields",
} as const satisfies Record<DictionaryKind, keyof Dictionaries>;

type DictionaryResult = {
  stages: Status;
  sources: DictionaryItem;
  "custom-fields": CustomField;
};

export function useDictionaryMutations<K extends DictionaryKind>(kind: K) {
  const client = useQueryClient();
  const onSuccess = () => invalidateAll(client);
  const create = useMutation({
    mutationFn: (payload: DictionaryPayload[K]) =>
      api.post<DictionaryResult[K]>(`/${kind}`, payload),
    onSuccess,
  });
  const update = useMutation({
    mutationFn: ({
      id,
      payload,
    }: {
      id: number;
      payload: DictionaryPayload[K];
    }) => api.put<DictionaryResult[K]>(`/${kind}/${id}`, payload),
    onSuccess,
  });
  const remove = useMutation({
    mutationFn: (id: number) => api.delete(`/${kind}/${id}`),
    onSuccess,
  });
  const reorder = useMutation({
    mutationFn: (ids: number[]) => api.put<void>(`/${kind}/reorder`, { ids }),
    // the dragged row stays where it was dropped instead of jumping back until refetch
    onMutate: (ids) => {
      const listKey = DICTIONARY_LIST[kind];
      client.setQueryData<Dictionaries>(keys.dictionaries, (current) => {
        if (!current) return current;
        const rank = (id: number) => ids.indexOf(id);
        const sorted = [...current[listKey]].sort(
          (a, b) => rank(a.id) - rank(b.id),
        );
        return { ...current, [listKey]: sorted };
      });
    },
    onSettled: onSuccess,
  });
  return { create, update, remove, reorder };
}

export function useCompanies(filters: CompanyFilters, sort: CompanySort) {
  const query = companyApiQuery(filters, sort);
  return useQuery({
    queryKey: [...keys.companies, query],
    queryFn: () => api.get<CompanyListItem[]>("/companies", query),
    placeholderData: keepPreviousData,
  });
}

export function useCompanyOptions() {
  return useQuery({
    queryKey: keys.companyOptions,
    queryFn: () => api.get<CompanyOptions>("/companies/options"),
  });
}

export function useCompany(id: number | null) {
  return useQuery({
    queryKey: keys.company(id ?? 0),
    queryFn: () => api.get<Company>(`/companies/${id}`),
    enabled: id !== null,
  });
}

export function useSaveCompany(id: number | null) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: CompanyInput) =>
      id === null
        ? api.post<Company>("/companies", input)
        : api.put<Company>(`/companies/${id}`, input),
    onSuccess: (company) =>
      storeRecord(client, keys.company(company.id), company),
  });
}

export function useDeleteCompany() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => api.delete(`/companies/${id}`),
    onSuccess: (_, id) => {
      client.removeQueries({ queryKey: keys.company(id) });
      invalidateAll(client);
    },
  });
}

export type ActionListQuery = {
  progress?: ActionProgress[];
  application?: number;
  company_id?: number;
};

export function useActions(query: ActionListQuery) {
  return useQuery({
    queryKey: [...keys.actions, "list", query],
    queryFn: () => api.get<Action[]>("/actions", query),
  });
}

export function useActionCalendar(range: { from: string; to: string } | null) {
  return useQuery({
    queryKey: [...keys.actions, "calendar", range],
    queryFn: () => api.get<ActionCalendar>("/actions/calendar", range ?? {}),
    enabled: range !== null,
    placeholderData: keepPreviousData,
  });
}

export function useAction(id: number) {
  return useQuery({
    queryKey: keys.action(id),
    queryFn: () => api.get<Action>(`/actions/${id}`),
  });
}

export function useSaveAction(id: number | null) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: ActionInput) =>
      id === null
        ? api.post<Action>("/actions", input)
        : api.put<Action>(`/actions/${id}`, input),
    onSuccess: (action) => storeRecord(client, keys.action(action.id), action),
  });
}

/** Files of a saved action; the action query refetches to show the change */
export function useUploadActionFile() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ actionId, file }: { actionId: number; file: File }) => {
      const body = new FormData();
      body.append("file", file);
      return api.post<ActionFile>(`/actions/${actionId}/files`, body);
    },
    onSuccess: (_, { actionId }) =>
      client.invalidateQueries({ queryKey: keys.action(actionId) }),
  });
}

export function useDeleteActionFile(actionId: number) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (fileId: number) => api.delete(`/action-files/${fileId}`),
    onSuccess: () =>
      client.invalidateQueries({ queryKey: keys.action(actionId) }),
  });
}

export function useDeleteAction() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => api.delete(`/actions/${id}`),
    onSuccess: (_, id) => {
      client.removeQueries({ queryKey: keys.action(id) });
      invalidateAll(client);
    },
  });
}

/** The path avoids "state": ad blockers cut URLs containing "stat" */
export function useSetActionProgress() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, progress }: { id: number; progress: ActionProgress }) =>
      api.patch<ProgressResult>(`/actions/${id}/progress`, { progress }),
    onSuccess: ({ action }) =>
      storeRecord(client, keys.action(action.id), action),
  });
}

export function useSettings() {
  return useQuery({
    queryKey: keys.settings,
    queryFn: () => api.get<Settings>("/settings"),
    staleTime: 60_000,
  });
}

export function useSaveSettings() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: SettingsInput) => api.put<Settings>("/settings", input),
    onSuccess: (settings) => {
      client.setQueryData(keys.settings, settings);
      // reminder times depend on the timezone
      void client.invalidateQueries({ queryKey: keys.actions });
      void client.invalidateQueries({ queryKey: ["action"] });
    },
  });
}

export function useSendTestNotification() {
  return useMutation({
    mutationFn: () => api.post<void>("/notifications/test", {}),
  });
}

export function useImportHhVacancy() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: HhImportInput) =>
      api.post<Application>("/applications/import/hh", input),
    onSuccess: (application) =>
      storeRecord(client, keys.application(application.id), application),
  });
}

/** All versions of a resume, newest first, texts included for the diff */
export function useResumeVersions(id: number) {
  return useQuery({
    queryKey: keys.resumeVersions(id),
    queryFn: () => api.get<ResumeVersion[]>(`/resumes/${id}/versions`),
  });
}

/** A resume's name and usage show in applications and filters: every change refreshes all */
export function useResumeMutations() {
  const client = useQueryClient();
  const onSuccess = () => {
    invalidateAll(client);
    void client.invalidateQueries({ queryKey: ["resume-versions"] });
  };
  const create = useMutation({
    mutationFn: (name: string) => api.post<Resume>("/resumes", { name }),
    // the card reads the resume from the dictionaries: wait for them before it opens
    onSuccess: () => {
      onSuccess();
      return client.refetchQueries({ queryKey: keys.dictionaries });
    },
  });
  const saveVersion = useMutation({
    mutationFn: ({ id, input }: { id: number; input: ResumeVersionInput }) =>
      api.post<ResumeVersion>(`/resumes/${id}/versions`, input),
    onSuccess,
  });
  const archive = useMutation({
    mutationFn: ({ id, isArchived }: { id: number; isArchived: boolean }) =>
      api.put<Resume>(`/resumes/${id}/archive`, { archived: isArchived }),
    onSuccess,
  });
  const remove = useMutation({
    mutationFn: (id: number) => api.delete(`/resumes/${id}`),
    onSuccess,
  });
  const reorder = useMutation({
    mutationFn: (ids: number[]) => api.put<void>("/resumes/reorder", { ids }),
    // the dragged row stays where it was dropped instead of jumping back until refetch
    onMutate: (ids) => {
      client.setQueryData<Dictionaries>(keys.dictionaries, (current) => {
        if (!current) return current;
        const rank = (id: number) => ids.indexOf(id);
        const resumes = [...current.resumes].sort(
          (a, b) => rank(a.id) - rank(b.id),
        );
        return { ...current, resumes };
      });
    },
    onSettled: onSuccess,
  });
  return { create, saveVersion, archive, remove, reorder };
}

/** A file joins a version only when the version is saved */
export function useUploadResumeFile() {
  return useMutation({
    mutationFn: ({ resumeId, file }: { resumeId: number; file: File }) => {
      const body = new FormData();
      body.append("file", file);
      return api.post<ResumeFile>(`/resumes/${resumeId}/files`, body);
    },
  });
}

export function useLogin() {
  return useMutation({
    mutationFn: (input: LoginInput) => api.post<User>("/login", input),
  });
}

export function useLogout() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => api.post<void>("/logout", {}),
    onSuccess: () => {
      // nothing of this account stays cached for the next one
      client.clear();
      forgetUnsavedChanges();
      window.location.assign("/login");
    },
  });
}
