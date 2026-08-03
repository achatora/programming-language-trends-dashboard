import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DashboardPage } from "./DashboardPage";

const datasetStatus = {
  label: "Imported public dataset",
  is_sample: false,
  has_data: true,
  latest_import_at: "2026-08-03T12:40:03.215084Z",
  language_count: 344,
  source_count: 5,
  popularity_record_count: 273,
  ranking_record_count: 2024,
  job_demand_record_count: 196,
  developer_usage_record_count: 237
};

function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        retry: false,
        refetchOnWindowFocus: false
      }
    }
  });
}

function jsonResponse(payload: unknown) {
  return Promise.resolve(
    new Response(JSON.stringify(payload), {
      status: 200,
      headers: {
        "Content-Type": "application/json"
      }
    })
  );
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe("DashboardPage", () => {
  it("renders empty dashboard states for sources without popularity arrays instead of crashing", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((input) => {
      const url = String(input);
      if (url.includes("/sources")) {
        return jsonResponse({
          data: [
            { id: 3, name: "GitHub", description: "Repository activity", measurement_type: "repository_activity" },
            { id: 1, name: "TIOBE", description: "Popularity index", measurement_type: "popularity_index" }
          ],
          meta: { dataset_status: datasetStatus }
        });
      }
      if (url.includes("/dashboard")) {
        return jsonResponse({
          data: {
            cards: [
              { label: "Most Popular Language", value: "No data", context: "No popularity records are available yet.", source: "GitHub" }
            ],
            top_languages: null,
            popularity_over_time: null,
            fastest_growing: null,
            highest_job_demand: null,
            last_updated_at: "2026-08-03T12:40:03.215084Z",
            dataset_status: datasetStatus
          },
          meta: { dataset_status: datasetStatus }
        });
      }
      throw new Error(`Unexpected fetch URL: ${url}`);
    });

    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter initialEntries={["/dashboard?source=GitHub"]}>
          <DashboardPage />
        </MemoryRouter>
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("No popularity data returned")).toBeInTheDocument();
      expect(screen.getByText("No chart data available")).toBeInTheDocument();
      expect(screen.getByText("Not enough data for growth analysis")).toBeInTheDocument();
      expect(screen.getByText("No job-demand records returned")).toBeInTheDocument();
    });
  });
});
