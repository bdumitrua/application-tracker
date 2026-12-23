import { Navigate, type RouteObject } from "react-router";
import { RecordPage } from "@/components/layout/RecordPage";
import { RootLayout, type RouteHandle } from "@/components/layout/RootLayout";
import { SignedInShell } from "@/components/layout/SignedInShell";
import { ActionScreen } from "@/views/ActionScreen";
import { ActionsScreen } from "@/views/ActionsScreen";
import { ApplicationScreen } from "@/views/ApplicationScreen";
import { BoardScreen } from "@/views/BoardScreen";
import { CompaniesScreen } from "@/views/CompaniesScreen";
import { CompanyScreen } from "@/views/CompanyScreen";
import { ErrorScreen } from "@/views/ErrorScreen";
import { HhImportScreen } from "@/views/HhImportScreen";
import { LoginScreen } from "@/views/LoginScreen";
import { MailingScreen } from "@/views/MailingScreen";
import { MailingsScreen } from "@/views/MailingsScreen";
import { NewActionScreen } from "@/views/NewActionScreen";
import { NewApplicationScreen } from "@/views/NewApplicationScreen";
import { NewCompanyScreen } from "@/views/NewCompanyScreen";
import { NotFoundScreen } from "@/views/NotFoundScreen";
import { ResumeScreen } from "@/views/ResumeScreen";
import { ResumesScreen } from "@/views/ResumesScreen";
import { SettingsScreen } from "@/views/SettingsScreen";
import { TableScreen } from "@/views/TableScreen";

const titled = (title: string): RouteHandle => ({ title });

/** Every page of the app; record pages take a numeric id */
const pages: RouteObject[] = [
  { path: "/board", element: <BoardScreen />, handle: titled("Доска") },
  { path: "/table", element: <TableScreen />, handle: titled("Таблица") },
  {
    path: "/applications/new",
    element: <NewApplicationScreen />,
    handle: titled("Новый отклик"),
  },
  {
    path: "/applications/:id",
    element: <RecordPage screen={ApplicationScreen} />,
  },
  {
    path: "/companies",
    element: <CompaniesScreen />,
    handle: titled("Компании"),
  },
  {
    path: "/companies/new",
    element: <NewCompanyScreen />,
    handle: titled("Новая компания"),
  },
  { path: "/companies/:id", element: <RecordPage screen={CompanyScreen} /> },
  { path: "/actions", element: <ActionsScreen />, handle: titled("Задачи") },
  {
    path: "/actions/new",
    element: <NewActionScreen />,
    handle: titled("Новая задача"),
  },
  { path: "/actions/:id", element: <RecordPage screen={ActionScreen} /> },
  { path: "/resumes", element: <ResumesScreen />, handle: titled("Резюме") },
  { path: "/resumes/:id", element: <RecordPage screen={ResumeScreen} /> },
  {
    path: "/mailings",
    element: <MailingsScreen />,
    handle: titled("Рассылки"),
  },
  {
    path: "/mailings/new",
    element: <MailingScreen id={null} />,
    handle: titled("Новая рассылка"),
  },
  { path: "/mailings/:id", element: <RecordPage screen={MailingScreen} /> },
  {
    path: "/settings",
    element: <SettingsScreen />,
    handle: titled("Настройки"),
  },
  {
    path: "/import/hh",
    element: <HhImportScreen />,
    handle: titled("Импорт с hh.ru"),
  },
  { path: "*", element: <NotFoundScreen /> },
];

export const routes: RouteObject[] = [
  {
    element: <RootLayout />,
    errorElement: <ErrorScreen />,
    children: [
      { path: "/", element: <Navigate to="/board" replace /> },
      // no navigation and no account data on the login page
      { path: "/login", element: <LoginScreen />, handle: titled("Вход") },
      {
        element: <SignedInShell />,
        // a broken page keeps the navigation around it
        children: [{ errorElement: <ErrorScreen />, children: pages }],
      },
    ],
  },
];
