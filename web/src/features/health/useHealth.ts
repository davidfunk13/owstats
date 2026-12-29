import { useQuery, type UseQueryResult } from "@tanstack/react-query";

import request from "@/api/request";

type FetchHealth = () => Promise<string>;
type UseHealth = () => UseQueryResult<string>;

const fetchHealth: FetchHealth = async () => {
  const response = await request("/health");

  return response.text();
};

const useHealth: UseHealth = () =>
  useQuery({ queryKey: ["health"], queryFn: fetchHealth, retry: false });

export default useHealth;
