import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ComparisonPage } from "./ComparisonPage";
import { TrendsPage } from "./TrendsPage";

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

describe("TrendsPage", () => {
  it("shows empty states when the trends API returns null data", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((input) => {
      const url = String(input);
      if (url.includes("/languages")) {
        return jsonResponse({
          data: [
            { id: 1, name: "Python", slug: "python", category: "General Purpose" },
            { id: 2, name: "JavaScript", slug: "javascript", category: "Web" },
            { id: 3, name: "Java", slug: "java", category: "Enterprise" },
            { id: 4, name: "Go", slug: "go", category: "Systems" }
          ],
          meta: { dataset_status: datasetStatus }
        });
      }
      if (url.includes("/sources")) {
        return jsonResponse({
          data: [{ id: 1, name: "TIOBE", description: "Popularity", measurement_type: "index" }],
          meta: { dataset_status: datasetStatus }
        });
      }
      if (url.includes("/trends")) {
        return jsonResponse({
          data: null,
          meta: { dataset_status: datasetStatus }
        });
      }
      throw new Error(`Unexpected fetch URL: ${url}`);
    });

    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter initialEntries={["/trends?languages=python,javascript&source=TIOBE&start_year=2015&end_year=2024"]}>
          <TrendsPage />
        </MemoryRouter>
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("No trend points returned")).toBeInTheDocument();
      expect(screen.getByText("No rows for current filters")).toBeInTheDocument();
    });
  });
});

describe("ComparisonPage", () => {
  it("renders a safe empty chart state when comparison trend series is null", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation((input) => {
      const url = String(input);
      if (url.includes("/languages")) {
        return jsonResponse({
          data: [
            { id: 1, name: "Python", slug: "python", category: "General Purpose" },
            { id: 2, name: "Go", slug: "go", category: "Systems" }
          ],
          meta: { dataset_status: datasetStatus }
        });
      }
      if (url.includes("/sources")) {
        return jsonResponse({
          data: [{ id: 1, name: "TIOBE", description: "Popularity", measurement_type: "index" }],
          meta: { dataset_status: datasetStatus }
        });
      }
      if (url.includes("/compare")) {
        return jsonResponse({
          data: {
            first: { id: 1, name: "Python", slug: "python", category: "General Purpose" },
            second: { id: 2, name: "Go", slug: "go", category: "Systems" },
            metrics: [],
            trend_series: null,
            summary: "Comparison summary"
          },
          meta: { dataset_status: datasetStatus }
        });
      }
      throw new Error(`Unexpected fetch URL: ${url}`);
    });

    render(
      <QueryClientProvider client={createQueryClient()}>
        <MemoryRouter initialEntries={["/compare?first=python&second=go&source=TIOBE&start_year=2015&end_year=2024"]}>
          <ComparisonPage />
        </MemoryRouter>
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("Python vs Go")).toBeInTheDocument();
      expect(screen.getByText("No trend points returned")).toBeInTheDocument();
    });
  });
});
