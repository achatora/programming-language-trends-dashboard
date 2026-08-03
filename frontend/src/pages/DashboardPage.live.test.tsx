import { execSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it } from "vitest";
import { DashboardPage } from "./DashboardPage";

const describeIf = process.env.RUN_LIVE_REFRESH_TEST === "1" ? describe : describe.skip;
const frontendDir = process.cwd();
const repoRoot = path.resolve(frontendDir, "..");
const backendDir = path.resolve(repoRoot, "backend");
const popularityPath = path.resolve(repoRoot, "data", "popularity.csv");
const originalPopularity = readFileSync(popularityPath, "utf8");

function runImporter() {
  execSync(
    "env DATABASE_URL=postgres://postgres:postgres@localhost:5432/language_trends?sslmode=disable GOCACHE=/tmp/go-build-cache GOMODCACHE=/tmp/go-mod-cache go run -buildvcs=false ./cmd/importer -data-dir ../data",
    {
      cwd: backendDir,
      stdio: "pipe"
    }
  );
}

describeIf("DashboardPage live refresh", () => {
  afterEach(() => {
    writeFileSync(popularityPath, originalPopularity);
    runImporter();
  });

  it(
    "updates the most popular language card without a manual page refresh",
    async () => {
      const queryClient = new QueryClient({
        defaultOptions: {
          queries: {
            retry: 0,
            refetchOnWindowFocus: true
          }
        }
      });

      render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter initialEntries={["/dashboard"]}>
            <DashboardPage />
          </MemoryRouter>
        </QueryClientProvider>
      );

      await waitFor(
        () => {
          const card = screen.getByText("Most Popular Language").closest("article");
          expect(card).not.toBeNull();
          expect(within(card!).getByText("Python")).toBeInTheDocument();
        },
        { timeout: 20000 }
      );

      const updatedPopularity = originalPopularity.replace("Java,2024,TIOBE,8.2", "Java,2024,TIOBE,18.2");
      writeFileSync(popularityPath, updatedPopularity);
      runImporter();

      await waitFor(
        () => {
          const card = screen.getByText("Most Popular Language").closest("article");
          expect(card).not.toBeNull();
          expect(within(card!).getByText("Java")).toBeInTheDocument();
        },
        { timeout: 25000 }
      );
    },
    40000
  );
});
