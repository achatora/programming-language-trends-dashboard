import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { buildPath, getJSON, liveQueryOptions } from "../api/client";
import { LiveDataStatus } from "../components/LiveDataStatus";
import { PageHeader } from "../components/PageHeader";
import { Panel } from "../components/Panel";
import { StateMessage } from "../components/StateMessage";
import type { ApiMeta, JobDemandRow } from "../types/api";

const years = Array.from({ length: 10 }, (_, index) => 2015 + index);

function getMeta(...metas: Array<ApiMeta | undefined>) {
  return metas.find(Boolean);
}

function formatCurrency(value: number | null) {
  if (value === null) {
    return "N/A";
  }

  return new Intl.NumberFormat(undefined, {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: 0
  }).format(value);
}

function formatRatio(value: number | null) {
  return value === null ? "N/A" : value.toFixed(2);
}

export function JobDemandPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const selectedYear = searchParams.get("year") ?? "";
  const selectedRegion = searchParams.get("region") ?? "Global";

  const jobDemandQuery = useQuery({
    queryKey: ["job-demand", selectedYear, selectedRegion],
    queryFn: async () =>
      getJSON<JobDemandRow[]>(
        buildPath("/job-demand", {
          year: selectedYear,
          region: selectedRegion
        })
      ),
    ...liveQueryOptions
  });

  const meta = getMeta(jobDemandQuery.data?.meta);
  const jobRows = jobDemandQuery.data?.data ?? [];
  const aggregatedRows = useMemo(() => {
    const grouped = new Map<string, { language: string; job_postings: number }>();
    for (const row of jobRows) {
      const current = grouped.get(row.slug) ?? { language: row.language, job_postings: 0 };
      current.job_postings += row.job_postings;
      grouped.set(row.slug, current);
    }
    return Array.from(grouped.values()).sort((left, right) => right.job_postings - left.job_postings).slice(0, 8);
  }, [jobRows]);

  function updateParam(key: string, value: string) {
    const nextParams = new URLSearchParams(searchParams);
    if (value === "") {
      nextParams.delete(key);
    } else {
      nextParams.set(key, value);
    }
    setSearchParams(nextParams, { replace: true });
  }

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Labor Market"
        title="Track employer demand for language skills"
        description="Job-posting counts, salary ranges, and demand-versus-usage ratios update automatically from the stored PostgreSQL records."
      />

      <LiveDataStatus
        meta={meta}
        isFetching={jobDemandQuery.isFetching}
        onRefresh={() => void jobDemandQuery.refetch()}
      />

      <Panel title="Demand filters" description="Keep the region and year filters in sync with the live polling query.">
        <div className="grid gap-4 md:grid-cols-2">
          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">Year</span>
            <select
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedYear}
              onChange={(event) => updateParam("year", event.target.value)}
            >
              <option value="">All years</option>
              {years.map((year) => (
                <option key={year} value={year}>
                  {year}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">Region</span>
            <input
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedRegion}
              onChange={(event) => updateParam("region", event.target.value)}
              placeholder="Global"
            />
          </label>
        </div>
      </Panel>

      {jobDemandQuery.isPending && !jobDemandQuery.data ? <StateMessage title="Loading job-demand data…" body="Fetching employer-demand records from the API." /> : null}

      {jobDemandQuery.isError ? (
        <StateMessage
          title="Unable to load data. Check that the backend is running."
          body={jobDemandQuery.error instanceof Error ? jobDemandQuery.error.message : "Job-demand data could not be loaded."}
        />
      ) : null}

      {meta?.dataset_status && !meta.dataset_status.has_data ? (
        <StateMessage title="No data has been imported yet." body="Run the importer before expecting job-demand views to populate." />
      ) : null}

      {jobDemandQuery.data ? (
        <>
          <Panel title="Top demand snapshot" description="Aggregated job-posting totals for the current filters.">
            {aggregatedRows.length === 0 ? (
              <StateMessage title="No job-demand rows returned" body="No stored demand records matched the selected filters." />
            ) : (
              <div className="h-[340px] w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={aggregatedRows}>
                    <CartesianGrid stroke="#d9e1ea" strokeDasharray="4 4" />
                    <XAxis dataKey="language" tickLine={false} axisLine={false} angle={-20} textAnchor="end" height={72} />
                    <YAxis tickLine={false} axisLine={false} />
                    <Tooltip />
                    <Bar dataKey="job_postings" fill="#ea580c" radius={[12, 12, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            )}
          </Panel>

          <Panel title="Demand table" description="No mock salary or ratio values are used when API requests fail.">
            {jobRows.length === 0 ? (
              <StateMessage title="No rows for current filters" body="Try another year or region." />
            ) : (
              <div className="overflow-x-auto">
                <table className="min-w-full text-left text-sm text-slate-700">
                  <thead>
                    <tr className="border-b border-slate-200 text-xs uppercase tracking-[0.18em] text-slate-500">
                      <th className="px-3 py-3">Language</th>
                      <th className="px-3 py-3">Year</th>
                      <th className="px-3 py-3">Region</th>
                      <th className="px-3 py-3">Sector</th>
                      <th className="px-3 py-3">Level</th>
                      <th className="px-3 py-3">Postings</th>
                      <th className="px-3 py-3">Salary Min</th>
                      <th className="px-3 py-3">Salary Max</th>
                      <th className="px-3 py-3">Usage %</th>
                      <th className="px-3 py-3">Demand/Usage</th>
                    </tr>
                  </thead>
                  <tbody>
                    {jobRows.map((row, index) => (
                      <tr key={`${row.slug}-${row.year}-${row.region}-${index}`} className="border-b border-slate-100">
                        <td className="px-3 py-3 font-medium text-ink">{row.language}</td>
                        <td className="px-3 py-3">{row.year}</td>
                        <td className="px-3 py-3">{row.region}</td>
                        <td className="px-3 py-3">{row.industry_sector}</td>
                        <td className="px-3 py-3">{row.experience_level}</td>
                        <td className="px-3 py-3">{row.job_postings.toLocaleString()}</td>
                        <td className="px-3 py-3">{formatCurrency(row.salary_min_usd)}</td>
                        <td className="px-3 py-3">{formatCurrency(row.salary_max_usd)}</td>
                        <td className="px-3 py-3">{row.developer_usage_percentage === null ? "N/A" : `${row.developer_usage_percentage.toFixed(1)}%`}</td>
                        <td className="px-3 py-3">{formatRatio(row.demand_to_usage_ratio)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Panel>
        </>
      ) : null}
    </div>
  );
}
