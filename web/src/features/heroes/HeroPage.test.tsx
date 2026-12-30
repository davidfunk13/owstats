import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import PageBoundary from "@/components/PageBoundary";
import HeroPage from "@/features/heroes/HeroPage";

type Row = Record<string, string>;
type Rows = Row[];
type OpenPage = (rows: Rows) => void;

const ana: Row = { name: "Ana", slug: "ana", role: "support" };
const reinhardt: Row = { name: "Reinhardt", slug: "reinhardt", role: "tank" };
const heroWithoutSlug: Row = { name: "Ana", role: "support" };

const openPage: OpenPage = (rows) => {
  vi.stubGlobal("fetch", async () => Response.json({ data: rows }));

  render(
    <QueryClientProvider client={new QueryClient()}>
      <PageBoundary>
        <HeroPage />
      </PageBoundary>
    </QueryClientProvider>,
  );
};

afterEach(cleanup);

test("a role button shows only that role", async () => {
  openPage([ana, reinhardt]);
  expect(await screen.findByText("Ana")).toBeTruthy();

  fireEvent.click(screen.getByRole("button", { name: "Tank" }));

  expect(screen.getByText("Reinhardt")).toBeTruthy();
  expect(screen.queryByText("Ana")).toBeNull();
});

test("an answer in the wrong shape shows an error", async () => {
  vi.spyOn(console, "error").mockReturnValue();
  openPage([heroWithoutSlug]);

  expect(await screen.findByRole("alert")).toBeTruthy();
});
