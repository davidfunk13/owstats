import { expect, test, vi } from "vitest";

import request from "@/api/request";
import RequestError from "@/api/RequestError";

test("asks the API and returns its answer", async () => {
  const answer = new Response("ok");
  const fetchStub = vi.fn(async () => answer);
  vi.stubGlobal("fetch", fetchStub);

  await expect(request("/health")).resolves.toBe(answer);
  expect(fetchStub).toHaveBeenCalledWith("/api/health");
});

test("fails when the API returns an error", async () => {
  vi.stubGlobal("fetch", async () => new Response(null, { status: 500 }));

  await expect(request("/health")).rejects.toThrow("/health: 500");
});

test("puts the status number on the error", async () => {
  vi.stubGlobal("fetch", async () => new Response(null, { status: 401 }));

  const failure = request("/health");

  await expect(failure).rejects.toBeInstanceOf(RequestError);
  await expect(failure).rejects.toMatchObject({ status: 401 });
});
