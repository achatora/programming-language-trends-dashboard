import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LiveDataStatus } from "./LiveDataStatus";

describe("LiveDataStatus", () => {
  it("renders refresh information and sample-data notice", () => {
    vi.setSystemTime(new Date("2026-08-03T12:30:15Z"));

    render(
      <LiveDataStatus
        meta={{
          last_updated_at: "2026-08-03T12:30:15Z",
          refresh_interval_seconds: 15,
          dataset_status: {
            label: "Sample dataset",
            is_sample: true,
            has_data: true,
            language_count: 10,
            source_count: 5,
            popularity_record_count: 20,
            ranking_record_count: 20,
            job_demand_record_count: 20,
            developer_usage_record_count: 20
          }
        }}
        isFetching={false}
        onRefresh={() => undefined}
      />
    );

    expect(screen.getByText("Live updates enabled")).toBeInTheDocument();
    expect(screen.getByText(/Refreshes every 15 seconds/)).toBeInTheDocument();
    expect(screen.getByText(/Sample data currently shown/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Refresh now" })).toBeInTheDocument();
  });
});
