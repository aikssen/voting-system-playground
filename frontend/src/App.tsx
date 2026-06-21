import { BrowserRouter, Route, Routes } from 'react-router-dom';
import type { ReactNode } from 'react';
import { QueryClientProvider } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { queryClient } from './lib/queryClient';
import { AuthProvider } from './lib/authContext';
import { ToastProvider } from './lib/toast';
import { AnnouncerProvider } from './lib/announcer';
import { Header } from './shell/Header';
import { ErrorBoundary } from './shell/ErrorBoundary';
import { NotFound } from './shell/NotFound';
import { LoginPage } from './features/auth/LoginPage';
import { SignupPage } from './features/auth/SignupPage';
import { ProtectedRoute } from './features/auth/ProtectedRoute';
import { HomePage } from './features/feature_list/HomePage';

type AppProps = {
  client?: QueryClient;
  router?: (children: ReactNode) => ReactNode;
};

function DefaultRouter(children: ReactNode): ReactNode {
  return <BrowserRouter>{children}</BrowserRouter>;
}

function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/signup" element={<SignupPage />} />
      <Route
        path="/"
        element={
          <ProtectedRoute>
            <HomePage />
          </ProtectedRoute>
        }
      />
      <Route path="*" element={<NotFound />} />
    </Routes>
  );
}

export function App({ client = queryClient, router = DefaultRouter }: AppProps = {}) {
  return (
    <ErrorBoundary>
      <QueryClientProvider client={client}>
        <AnnouncerProvider>
          <AuthProvider>
            <ToastProvider>
              {router(
                <>
                  <Header />
                  <AppRoutes />
                </>,
              )}
            </ToastProvider>
          </AuthProvider>
        </AnnouncerProvider>
      </QueryClientProvider>
    </ErrorBoundary>
  );
}
