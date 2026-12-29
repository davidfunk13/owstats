import RequestError from "@/api/RequestError";
import { API_PREFIX } from "@/config/api";

type SendRequest = (path: string) => Promise<Response>;

const request: SendRequest = async (path) => {
  const response = await fetch(`${API_PREFIX}${path}`);

  if (!response.ok) {
    throw new RequestError(path, response.status);
  }

  return response;
};

export default request;
