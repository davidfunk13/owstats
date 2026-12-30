import { useQueryErrorResetBoundary } from "@tanstack/react-query";
import { type FC, type PropsWithChildren, Suspense } from "react";
import { ErrorBoundary } from "react-error-boundary";

import PageError from "@/components/PageError";

const PageBoundary: FC<PropsWithChildren> = ({ children }) => {
  const { reset } = useQueryErrorResetBoundary();

  return (
    <ErrorBoundary FallbackComponent={PageError} onReset={reset}>
      <Suspense fallback={<p>Loading</p>}>{children}</Suspense>
    </ErrorBoundary>
  );
};

export default PageBoundary;
