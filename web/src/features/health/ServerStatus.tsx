import type { FC } from "react";

import healthMessages from "@/features/health/healthMessages";
import useHealth from "@/features/health/useHealth";

const ServerStatus: FC = () => {
  const { status } = useHealth();

  return <p role={"status"}>{healthMessages[status]}</p>;
};

export default ServerStatus;
