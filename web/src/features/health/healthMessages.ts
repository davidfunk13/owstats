import type { QueryStatus } from "@tanstack/react-query";

type HealthMessages = Record<QueryStatus, string>;

const healthMessages: HealthMessages = {
  pending: "Checking server",
  success: "Server is up",
  error: "Server is down",
};

export default healthMessages;
