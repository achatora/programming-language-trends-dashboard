import { useEffect, useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { buildPath, getJSON, liveQueryOptions } from "../api/client";
import { LiveDataStatus } from "../components/LiveDataStatus";
import { Panel } from "../components/Panel";
import { PageHeader } from "../components/PageHeader";
import { StateMessage } from "../components/StateMessage";
import type { ApiMeta, ComparisonResponse, DataSource, Language } from "../types/api";

const minYear = 2015;
const maxYear = 2024;
const preferredComparisonSlugs = ["python", "javascript", "java", "go", "typescript", "csharp"];

type ComparisonChartRow = {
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

function buildChartRows(data: ComparisonResponse | undefined) {
  if (!data) {
    return [] as ComparisonChartRow[];
  }

  const rows = new Map<number, ComparisonChartRow>();
  for (const point of data.trend_series ?? []) {
    const existing = rows.get(point.year) ?? { year: point.year };
    existing[point.language] = point.value;
    rows.set(point.year, existing);
  }

  return Array.from(rows.values()).sort((left, right) => left.year - right.year);
}

function getMeta(...metas: Array<ApiMeta | undefined>) {
  return metas.find(Boolean);
}

function pickPreferredPair(availableSlugs: string[]) {
  const picked = preferredComparisonSlugs.filter((slug) => availableSlugs.includes(slug)).slice(0, 2);
  for (const slug of availableSlugs) {
    if (picked.includes(slug)) {
      continue;
    }
    picked.push(slug);
    if (picked.length === 2) {
      break;
    }
  }
  return picked;
}

export function ComparisonPage() {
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
  const selectedFirst = searchParams.get("first") ?? "";
  const selectedSecond = searchParams.get("second") ?? "";
  const selectedSource = searchParams.get("source") ?? "TIOBE";
  const selectedStartYear = parseSelectedYear(searchParams.get("start_year"), minYear);
  const selectedEndYear = parseSelectedYear(searchParams.get("end_year"), maxYear);

  useEffect(() => {
    if (languages.length < 2) {
      return;
    }

    const languageSlugs = languages.map((language) => language.slug);
    const [preferredFirst, preferredSecond] = pickPreferredPair(languageSlugs);
    const defaultFirst = languages.find((language) => language.slug === preferredFirst);
    const defaultSecond = languages.find((language) => language.slug === preferredSecond);
    if (!defaultFirst || !defaultSecond) {
      return;
    }

    const validSlugs = new Set(languages.map((language) => language.slug));
    const nextParams = new URLSearchParams(searchParams);
    let changed = false;

    if (!validSlugs.has(selectedFirst)) {
      nextParams.set("first", defaultFirst.slug);
      changed = true;
    }

    const nextFirst = nextParams.get("first") ?? defaultFirst.slug;
    if (!validSlugs.has(selectedSecond) || selectedSecond === nextFirst) {
      const fallbackSecond = languages.find((language) => language.slug !== nextFirst)?.slug ?? defaultSecond.slug;
      nextParams.set("second", fallbackSecond);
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
  }, [languages, searchParams, selectedFirst, selectedSecond, setSearchParams]);

  const readyToCompare =
    selectedFirst.length > 0 &&
    selectedSecond.length > 0 &&
    selectedFirst !== selectedSecond &&
    selectedStartYear <= selectedEndYear;

  const comparisonQuery = useQuery({
    queryKey: ["compare", selectedFirst, selectedSecond, selectedSource, selectedStartYear, selectedEndYear],
    queryFn: async () =>
      getJSON<ComparisonResponse>(
        buildPath("/compare", {
          first: selectedFirst,
          second: selectedSecond,
          source: selectedSource,
          start_year: selectedStartYear,
          end_year: selectedEndYear
        })
      ),
    enabled: readyToCompare,
    ...liveQueryOptions
  });

  const meta = getMeta(comparisonQuery.data?.meta, languagesQuery.data?.meta, sourcesQuery.data?.meta);
  const comparison = comparisonQuery.data?.data;
  const chartRows = useMemo(() => buildChartRows(comparison), [comparison]);

  function updateParam(key: string, value: string) {
    const nextParams = new URLSearchParams(searchParams);
    nextParams.set(key, value);
    setSearchParams(nextParams, { replace: true });
  }

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Comparison"
        title="Contrast two languages using stored metrics"
        description="Rule-based comparison results are derived from imported numerical data and refreshed automatically while this page stays open."
      />

      <LiveDataStatus
        meta={meta}
        isFetching={comparisonQuery.isFetching || languagesQuery.isFetching || sourcesQuery.isFetching}
        onRefresh={() => void Promise.all([comparisonQuery.refetch(), languagesQuery.refetch(), sourcesQuery.refetch()])}
      />

      <Panel title="Comparison controls" description="The active filters are baked into the query key used for the 15-second polling cycle.">
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-5">
          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">First language</span>
            <select
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedFirst}
              onChange={(event) => updateParam("first", event.target.value)}
            >
              {languages.map((language) => (
                <option key={language.slug} value={language.slug}>
                  {language.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-2 text-sm text-slate-700">
            <span className="font-medium text-ink">Second language</span>
            <select
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedSecond}
              onChange={(event) => updateParam("second", event.target.value)}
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

      {!readyToCompare && languages.length >= 2 ? (
        <StateMessage title="Choose two different languages" body="The comparison view needs distinct language selections and a valid year range." />
      ) : null}

      {comparisonQuery.isPending && !comparisonQuery.data ? <StateMessage title="Loading comparison data…" body="Calculating PostgreSQL-backed comparison metrics." /> : null}

      {comparisonQuery.isError ? (
        <StateMessage
          title="Unable to load data. Check that the backend is running."
          body={comparisonQuery.error instanceof Error ? comparisonQuery.error.message : "Comparison data could not be loaded."}
        />
      ) : null}

      {meta?.dataset_status && !meta.dataset_status.has_data ? (
        <StateMessage title="No data has been imported yet." body="Run the importer before expecting comparison results." />
      ) : null}

      {comparisonQuery.data && !comparison ? (
        <StateMessage title="No comparison payload returned" body="Try a different source, language pair, or year range." />
      ) : null}

      {comparison ? (
        <>
          <Panel
            title={`${comparison.first.name} vs ${comparison.second.name}`}
            description="The summary and metrics below refresh automatically when the imported dataset changes."
          >
            <div className="grid gap-4 lg:grid-cols-[1.3fr_0.7fr]">
              <div className="rounded-[1.75rem] bg-slate-50 p-5">
                <p className="text-sm leading-7 text-slate-700">{comparison.summary}</p>
              </div>
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-1">
                <div className="rounded-[1.75rem] border border-slate-200/80 bg-white p-5">
                  <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">Source</p>
                  <p className="mt-2 font-display text-2xl font-bold text-ink">{selectedSource}</p>
                  <p className="mt-2 text-sm leading-6 text-slate-600">
                    Window: {selectedStartYear} to {selectedEndYear}
                  </p>
                </div>
                <div className="rounded-[1.75rem] border border-slate-200/80 bg-white p-5">
                  <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">Metric count</p>
                  <p className="mt-2 font-display text-2xl font-bold text-ink">{comparison.metrics.length}</p>
                  <p className="mt-2 text-sm leading-6 text-slate-600">Every metric is recalculated from database records instead of client-side mock values.</p>
                </div>
              </div>
            </div>
          </Panel>

          <Panel title="Metric breakdown" description="The scoring direction is shown explicitly so the deterministic summary stays transparent.">
            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              {comparison.metrics.map((metric) => (
                <article key={metric.label} className="rounded-[1.75rem] border border-slate-200/80 bg-white p-5">
                  <div className="flex items-start justify-between gap-3">
                    <div>
                      <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">{metric.label}</p>
                      <p className="mt-2 text-sm font-medium text-slate-600">{metric.lower_is_better ? "Lower is better" : "Higher is better"}</p>
                    </div>
                    <span
                      className={[
                        "rounded-full px-3 py-1 text-xs font-semibold",
                        metric.lower_is_better ? "bg-amber-100 text-amber-700" : "bg-emerald-100 text-emerald-700"
                      ].join(" ")}
                    >
                      {metric.lower_is_better ? "Lower wins" : "Higher wins"}
                    </span>
                  </div>

                  <div className="mt-5 grid gap-3 sm:grid-cols-2">
                    <div className="rounded-2xl bg-slate-50 p-4">
                      <p className="text-xs font-semibold uppercase tracking-[0.16em] text-slate-500">{comparison.first.name}</p>
                      <p className="mt-2 font-display text-2xl font-bold text-ink">{metric.first_display}</p>
                    </div>
                    <div className="rounded-2xl bg-slate-50 p-4">
                      <p className="text-xs font-semibold uppercase tracking-[0.16em] text-slate-500">{comparison.second.name}</p>
                      <p className="mt-2 font-display text-2xl font-bold text-ink">{metric.second_display}</p>
                    </div>
                  </div>
                </article>
              ))}
            </div>
          </Panel>

          <Panel title="Trend series" description="The line chart below uses the same source and year window as the summary and metric cards.">
            {chartRows.length === 0 ? (
              <StateMessage title="No trend points returned" body="No popularity series matched the selected comparison filters." />
            ) : (
              <div className="h-[360px] w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={chartRows}>
                    <CartesianGrid stroke="#d9e1ea" strokeDasharray="4 4" />
                    <XAxis dataKey="year" tickLine={false} axisLine={false} />
                    <YAxis tickLine={false} axisLine={false} />
                    <Tooltip />
                    <Legend />
                    <Line type="monotone" dataKey={comparison.first.name} stroke="#1d4ed8" strokeWidth={3} dot={{ r: 3 }} />
                    <Line type="monotone" dataKey={comparison.second.name} stroke="#ea580c" strokeWidth={3} dot={{ r: 3 }} />
                  </LineChart>
                </ResponsiveContainer>
              </div>
            )}
          </Panel>
        </>
      ) : null}
    </div>
  );
}
