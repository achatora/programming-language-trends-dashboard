import { useEffect, useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { buildPath, getJSON, liveQueryOptions } from "../api/client";
import { LiveDataStatus } from "../components/LiveDataStatus";
import { PageHeader } from "../components/PageHeader";
import { Panel } from "../components/Panel";
import { StateMessage } from "../components/StateMessage";
import type { ApiMeta, DataSource, Language, TrendPoint } from "../types/api";

const minYear = 2015;
const maxYear = 2024;
const preferredTrendSlugs = ["python", "javascript", "java", "go", "typescript", "csharp"];

type ChartRow = {
  year: number;
  [key: string]: number | string | null;
};

function parseSelectedYear(value: string | null, fallback: number) {
  const parsed = Number(value);
  if (!Number.isInteger(parsed) || parsed < minYear || parsed > maxYear) {
    return fallback;
  }
  return parsed;
}

function buildChartRows(points: TrendPoint[]) {
  const rows = new Map<number, ChartRow>();
  for (const point of points) {
    const row = rows.get(point.year) ?? { year: point.year };
    row[point.language] = point.value;
    rows.set(point.year, row);
  }
  return Array.from(rows.values()).sort((left, right) => left.year - right.year);
}

function getMeta(...metas: Array<ApiMeta | undefined>) {
  return metas.find(Boolean);
}

function pickPreferredLanguages(availableSlugs: string[], limit: number) {
  const picked = preferredTrendSlugs.filter((slug) => availableSlugs.includes(slug));
  if (picked.length >= limit) {
    return picked.slice(0, limit);
  }

  for (const slug of availableSlugs) {
    if (picked.includes(slug)) {
      continue;
    }
    picked.push(slug);
    if (picked.length === limit) {
      break;
    }
  }

  return picked;
}

export function TrendsPage() {
  const [searchParams, setSearchParams] = useSearchParams();

  const languagesQuery = useQuery({
    queryKey: ["languages"],
    queryFn: async () => getJSON<Language[]>("/languages"),
    ...liveQueryOptions
  });

  const sourcesQuery = useQuery({
    queryKey: ["sources"],
    queryFn: async () => getJSON<DataSource[]>("/sources"),
    ...liveQueryOptions
  });

  const languages = languagesQuery.data?.data ?? [];
  const selectedLanguages = (searchParams.get("languages") ?? "")
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
  const selectedSource = searchParams.get("source") ?? "TIOBE";
  const selectedStartYear = parseSelectedYear(searchParams.get("start_year"), minYear);
  const selectedEndYear = parseSelectedYear(searchParams.get("end_year"), maxYear);

  useEffect(() => {
    if (languages.length === 0) {
      return;
    }

    const languageSlugs = languages.map((language) => language.slug);
    const validSlugs = new Set(languageSlugs);
    const current = selectedLanguages.filter((slug) => validSlugs.has(slug));
    const defaults = current.length > 0 ? current : pickPreferredLanguages(languageSlugs, Math.min(4, languages.length));
    const nextParams = new URLSearchParams(searchParams);
    let changed = false;

    if (defaults.join(",") !== (searchParams.get("languages") ?? "")) {
      nextParams.set("languages", defaults.join(","));
      changed = true;
    }
    if (!searchParams.get("source")) {
      nextParams.set("source", "TIOBE");
      changed = true;
    }
    if (!searchParams.get("start_year")) {
      nextParams.set("start_year", String(minYear));
      changed = true;
    }
    if (!searchParams.get("end_year")) {
      nextParams.set("end_year", String(maxYear));
      changed = true;
    }

    if (changed) {
      setSearchParams(nextParams, { replace: true });
    }
  }, [languages, searchParams, selectedLanguages, setSearchParams]);

  const trendsQuery = useQuery({
    queryKey: ["trends", selectedLanguages, selectedSource, selectedStartYear, selectedEndYear],
    queryFn: async () =>
      getJSON<TrendPoint[]>(
        buildPath("/trends", {
          languages: selectedLanguages.join(","),
          source: selectedSource,
          start_year: selectedStartYear,
          end_year: selectedEndYear
        })
      ),
    enabled: selectedLanguages.length > 0 && selectedStartYear <= selectedEndYear,
    ...liveQueryOptions
  });

  const meta = getMeta(trendsQuery.data?.meta, languagesQuery.data?.meta, sourcesQuery.data?.meta);
  const trendPoints = trendsQuery.data?.data ?? [];
  const chartRows = useMemo(() => buildChartRows(trendPoints), [trendPoints]);
  const palette = ["#1d4ed8", "#ea580c", "#059669", "#7c3aed", "#dc2626", "#0891b2"];

  function updateParam(key: string, value: string) {
    const nextParams = new URLSearchParams(searchParams);
    nextParams.set(key, value);
    setSearchParams(nextParams, { replace: true });
  }

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Trends"
        title="Compare language trajectories over time"
        description="Compare one or more languages across a selected source and year window without blending incompatible methodologies."
      />

      <LiveDataStatus
        meta={meta}
        isFetching={trendsQuery.isFetching || languagesQuery.isFetching || sourcesQuery.isFetching}
        onRefresh={() => void Promise.all([trendsQuery.refetch(), languagesQuery.refetch(), sourcesQuery.refetch()])}
      />

      <Panel title="Trend filters" description="Every filter is included in the query key so background polling stays aligned with the current view.">
        <div className="grid gap-4 lg:grid-cols-[1.4fr_1fr_0.8fr_0.8fr]">
          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">Languages</span>
            <select
              multiple
              size={6}
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedLanguages}
              onChange={(event) => {
                const next = Array.from(event.target.selectedOptions, (option) => option.value);
                updateParam("languages", next.join(","));
              }}
            >
              {languages.map((language) => (
                <option key={language.slug} value={language.slug}>
                  {language.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">Source</span>
            <select
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedSource}
              onChange={(event) => updateParam("source", event.target.value)}
            >
              {(sourcesQuery.data?.data ?? []).map((source) => (
                <option key={source.id} value={source.name}>
                  {source.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">Start year</span>
            <input
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              type="number"
              min={minYear}
              max={selectedEndYear}
              value={selectedStartYear}
              onChange={(event) => updateParam("start_year", event.target.value)}
            />
          </label>

          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">End year</span>
            <input
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              type="number"
              min={selectedStartYear}
              max={maxYear}
              value={selectedEndYear}
              onChange={(event) => updateParam("end_year", event.target.value)}
            />
          </label>
        </div>
      </Panel>

      {trendsQuery.isPending && !trendsQuery.data ? <StateMessage title="Loading trend data…" body="Fetching PostgreSQL-backed language trend series." /> : null}

      {trendsQuery.isError ? (
        <StateMessage
          title="Unable to load data. Check that the backend is running."
          body={trendsQuery.error instanceof Error ? trendsQuery.error.message : "Trend data could not be loaded."}
        />
      ) : null}

      {meta?.dataset_status && !meta.dataset_status.has_data ? (
        <StateMessage title="No data has been imported yet." body="Run the importer before expecting trend charts to populate." />
      ) : null}

      {trendsQuery.data ? (
        <>
          <Panel title="Trend chart" description="This chart refreshes automatically while the site is open and the selected filters stay active.">
            {chartRows.length === 0 ? (
              <StateMessage title="No trend points returned" body="No popularity records matched the selected source, languages, and year range." />
            ) : (
              <div className="h-[380px] w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={chartRows}>
                    <CartesianGrid stroke="#d9e1ea" strokeDasharray="4 4" />
                    <XAxis dataKey="year" tickLine={false} axisLine={false} />
                    <YAxis tickLine={false} axisLine={false} />
                    <Tooltip />
                    <Legend />
                    {selectedLanguages.map((slug, index) => {
                      const language = languages.find((item) => item.slug === slug);
                      if (!language) {
                        return null;
                      }
                      return <Line key={slug} type="monotone" dataKey={language.name} stroke={palette[index % palette.length]} strokeWidth={3} dot={{ r: 3 }} />;
                    })}
                  </LineChart>
                </ResponsiveContainer>
              </div>
            )}
          </Panel>

          <Panel title="Returned records" description="The table below mirrors the chart inputs and updates on the same 15-second polling cadence.">
            {trendPoints.length === 0 ? (
              <StateMessage title="No rows for current filters" body="Try another source or widen the year range." />
            ) : (
              <div className="overflow-x-auto">
                <table className="min-w-full text-left text-sm text-slate-700">
                  <thead>
                    <tr className="border-b border-slate-200 text-xs uppercase tracking-[0.18em] text-slate-500">
                      <th className="px-3 py-3">Language</th>
                      <th className="px-3 py-3">Year</th>
                      <th className="px-3 py-3">Source</th>
                      <th className="px-3 py-3">Value</th>
                    </tr>
                  </thead>
                  <tbody>
                    {trendPoints.map((row) => (
                      <tr key={`${row.slug}-${row.source}-${row.year}`} className="border-b border-slate-100">
                        <td className="px-3 py-3">{row.language}</td>
                        <td className="px-3 py-3">{row.year}</td>
                        <td className="px-3 py-3">{row.source}</td>
                        <td className="px-3 py-3">{row.value === null ? "N/A" : row.value.toFixed(2)}</td>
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
