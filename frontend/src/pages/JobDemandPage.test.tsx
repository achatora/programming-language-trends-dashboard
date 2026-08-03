import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { JobDemandPage } from "./JobDemandPage";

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

describe("JobDemandPage", () => {
  it("renders empty states instead of crashing when the API returns null for a filtered year", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((input) => {
      const url = String(input);
      if (url.includes("/job-demand")) {
        return jsonResponse({
          data: null,
          meta: { dataset_status: datasetStatus }
        });
      }
      throw new Error(`Unexpected fetch URL: ${url}`);
    });

    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter initialEntries={["/job-demand?year=2022&region=Global"]}>
          <JobDemandPage />
        </MemoryRouter>
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("No job-demand rows returned")).toBeInTheDocument();
      expect(screen.getByText("No rows for current filters")).toBeInTheDocument();
    });
  });
});
