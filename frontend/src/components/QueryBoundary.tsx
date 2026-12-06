import { Suspense, type ReactNode } from "react";
import { QueryErrorResetBoundary } from "@tanstack/react-query";
import { ErrorBoundary } from "react-error-boundary";
import { RetryAlert } from "@/components/RetryAlert";

export const QueryBoundary = ({
  loading,
  error,
  children,
}: {
  loading: ReactNode;
  error: string;
  children: ReactNode;
}) => (
  <QueryErrorResetBoundary>
    {({ reset }) => (
      <ErrorBoundary
        onReset={reset}
        fallbackRender={({ resetErrorBoundary }) => (
          <RetryAlert message={error} onRetry={resetErrorBoundary} />
        )}
      >
        <Suspense fallback={loading}>{children}</Suspense>
      </ErrorBoundary>
    )}
  </QueryErrorResetBoundary>
);
