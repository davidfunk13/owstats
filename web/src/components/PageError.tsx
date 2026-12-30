import type { FC } from "react";
import type { FallbackProps } from "react-error-boundary";

const PageError: FC<FallbackProps> = ({ resetErrorBoundary }) => (
  <div role={"alert"}>
    <p>This page could not load.</p>
    <button type={"button"} onClick={resetErrorBoundary}>
      Try again
    </button>
  </div>
);

export default PageError;
