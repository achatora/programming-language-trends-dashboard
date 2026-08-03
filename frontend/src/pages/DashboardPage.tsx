import { useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { Bar, BarChart, CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { buildPath, getJSON, liveQueryOptions } from "../api/client";
import { LiveDataStatus } from "../components/LiveDataStatus";
import { PageHeader } from "../components/PageHeader";
import { Panel } from "../components/Panel";
import { StateMessage } from "../components/StateMessage";
import { StatCard } from "../components/StatCard";
import type { ApiMeta, DashboardResponse, DataSource, TrendPoint } from "../types/api";

type ChartRow = {
  year: number;
  [key: string]: number | string | null;
};

function buildPopularityRows(points: TrendPoint[]) {
  const rows = new Map<number, ChartRow>();
  for (const point of points) {
    const row = rows.get(point.year) ?? { year: point.year };
    row[point.language] = point.value;
    rows.set(point.year, row);
  }
  return Array.from(rows.values()).sort((left, right) => left.year - right.year);
}

function getMeta(
  dashboardMeta?: ApiMeta,
  sourcesMeta?: ApiMeta
) {
  return dashboardMeta ?? sourcesMeta;
}

export function DashboardPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const selectedSource = searchParams.get("source") ?? "TIOBE";

  const sourcesQuery = useQuery({
    queryKey: ["sources"],
    queryFn: async () => getJSON<DataSource[]>("/sources"),
    ...liveQueryOptions
  });

  const dashboardQuery = useQuery({
    queryKey: ["dashboard", selectedSource],
    queryFn: async () => getJSON<DashboardResponse>(buildPath("/dashboard", { source: selectedSource })),
    ...liveQueryOptions
  });

  const sources = sourcesQuery.data?.data ?? [];
  const dashboard = dashboardQuery.data?.data;
  const meta = getMeta(dashboardQuery.data?.meta, sourcesQuery.data?.meta);
  const cards = dashboard?.cards ?? [];
  const topLanguages = dashboard?.top_languages ?? [];
  const popularitySeries = dashboard?.popularity_over_time ?? [];
  const fastestGrowing = dashboard?.fastest_growing ?? [];
  const highestJobDemand = dashboard?.highest_job_demand ?? [];
  const popularityRows = buildPopularityRows(popularitySeries);

  useEffect(() => {
    if (searchParams.get("source")) {
      return;
    }

    const nextParams = new URLSearchParams(searchParams);
    nextParams.set("source", "TIOBE");
    setSearchParams(nextParams, { replace: true });
  }, [searchParams, setSearchParams]);

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Overview"
        title="Programming language trends at a glance"
        description="This dashboard presents thesis-aligned summary indicators and chart-ready trend data from the imported CSV datasets."
      />

      <LiveDataStatus
        meta={meta}
        isFetching={dashboardQuery.isFetching || sourcesQuery.isFetching}
        onRefresh={() => void Promise.all([dashboardQuery.refetch(), sourcesQuery.refetch()])}
      />

      <Panel
        title="Dashboard controls"
        description="Switch the popularity source without breaking the PostgreSQL-backed data flow."
        action={
          <label className="text-sm text-slate-700">
            <span className="sr-only">Popularity source</span>
            <select
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedSource}
              onChange={(event) => {
                const nextParams = new URLSearchParams(searchParams);
                nextParams.set("source", event.target.value);
                setSearchParams(nextParams, { replace: true });
              }}
            >
              {sources.map((source) => (
                <option key={source.id} value={source.name}>
                  {source.name}
                </option>
              ))}
            </select>
          </label>
        }
      >
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <article className="rounded-3xl bg-slate-50 p-5">
            <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">Dataset label</p>
            <p className="mt-2 font-display text-2xl font-bold text-ink">{meta?.dataset_status?.label ?? "Unavailable"}</p>
            <p className="mt-3 text-sm leading-6 text-slate-600">PostgreSQL remains the source of truth for every metric shown on the dashboard.</p>
          </article>
          <article className="rounded-3xl bg-slate-50 p-5">
            <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">Imported records</p>
            <p className="mt-2 font-display text-2xl font-bold text-ink">
              {(meta?.dataset_status?.popularity_record_count ?? 0) +
                (meta?.dataset_status?.ranking_record_count ?? 0) +
                (meta?.dataset_status?.job_demand_record_count ?? 0) +
                (meta?.dataset_status?.developer_usage_record_count ?? 0)}
            </p>
            <p className="mt-3 text-sm leading-6 text-slate-600">Counts include popularity, rankings, job-demand, and developer-usage records currently stored in PostgreSQL.</p>
          </article>
          <article className="rounded-3xl bg-slate-50 p-5">
            <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">Languages tracked</p>
            <p className="mt-2 font-display text-2xl font-bold text-ink">{meta?.dataset_status?.language_count ?? 0}</p>
            <p className="mt-3 text-sm leading-6 text-slate-600">This count updates automatically after each successful importer run.</p>
          </article>
        </div>
      </Panel>

      {dashboardQuery.isPending && !dashboard ? <StateMessage title="Loading dashboard data…" body="Fetching summary cards and chart series from the API." /> : null}

      {dashboardQuery.isError ? (
        <StateMessage
          title="Unable to load data. Check that the backend is running."
          body={dashboardQuery.error instanceof Error ? dashboardQuery.error.message : "Dashboard data could not be loaded."}
        />
      ) : null}

      {meta?.dataset_status && !meta.dataset_status.has_data ? (
        <StateMessage title="No data has been imported yet." body="Start PostgreSQL, run migrations, and run the importer to populate the dashboard." />
      ) : null}

      {dashboard ? (
        <>
          <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {cards.map((card) => (
              <StatCard key={card.label} {...card} />
            ))}
          </section>

          <section className="grid gap-6 xl:grid-cols-2">
            <Panel title="Top languages" description="Latest popularity values for the selected source.">
              {topLanguages.length === 0 ? (
                <StateMessage title="No popularity data returned" body="The selected source does not yet have stored popularity records." />
              ) : (
                <div className="h-[320px] w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={topLanguages}>
                      <CartesianGrid stroke="#d9e1ea" strokeDasharray="4 4" />
                      <XAxis dataKey="language" tickLine={false} axisLine={false} angle={-20} textAnchor="end" height={72} />
                      <YAxis tickLine={false} axisLine={false} />
                      <Tooltip />
                      <Bar dataKey="value" fill="#1d4ed8" radius={[12, 12, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              )}
            </Panel>

            <Panel title="Popularity over time" description="Tracked language trajectories from PostgreSQL, refreshed in the background every 15 seconds.">
              {popularityRows.length === 0 ? (
                <StateMessage title="No chart data available" body="Run the importer with popularity data to populate this chart." />
              ) : (
                <div className="h-[320px] w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <LineChart data={popularityRows}>
                      <CartesianGrid stroke="#d9e1ea" strokeDasharray="4 4" />
                      <XAxis dataKey="year" tickLine={false} axisLine={false} />
                      <YAxis tickLine={false} axisLine={false} />
                      <Tooltip />
                      <Legend />
                      {Array.from(new Set(popularitySeries.map((point) => point.language))).map((language, index) => {
                        const palette = ["#1d4ed8", "#ea580c", "#059669", "#7c3aed", "#dc2626"];
                        return <Line key={language} type="monotone" dataKey={language} stroke={palette[index % palette.length]} strokeWidth={3} dot={{ r: 3 }} />;
                      })}
                    </LineChart>
                  </ResponsiveContainer>
                </div>
              )}
            </Panel>
          </section>

          <section className="grid gap-6 xl:grid-cols-2">
            <Panel title="Fastest growing" description="Calculated from imported trend records rather than hardcoded percentages.">
              {fastestGrowing.length === 0 ? (
                <StateMessage title="Not enough data for growth analysis" body="Growth needs at least two stored popularity records per language." />
              ) : (
                <div className="space-y-3">
                  {fastestGrowing.map((item) => (
                    <div key={item.slug} className="rounded-2xl bg-slate-50 px-4 py-3">
                      <div className="flex items-center justify-between gap-4">
                        <div>
                          <p className="font-medium text-ink">{item.language}</p>
                          <p className="text-sm text-slate-600">
                            {item.first_year} to {item.last_year}
                          </p>
                        </div>
                        <p className="font-display text-2xl font-bold text-ink">
                          {item.growth_rate === null ? "N/A" : `${item.growth_rate.toFixed(1)}%`}
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </Panel>

            <Panel title="Highest job demand" description="Latest stored job-posting totals from PostgreSQL.">
              {highestJobDemand.length === 0 ? (
                <StateMessage title="No job-demand records returned" body="Import job-demand CSV data to populate the demand chart." />
              ) : (
                <div className="h-[320px] w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={highestJobDemand}>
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
          </section>
        </>
      ) : null}
    </div>
  );
}
