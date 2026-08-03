import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { buildPath, getJSON, liveQueryOptions } from "../api/client";
import { LiveDataStatus } from "../components/LiveDataStatus";
import { PageHeader } from "../components/PageHeader";
import { Panel } from "../components/Panel";
import { StateMessage } from "../components/StateMessage";
import type { ApiMeta, DataSource, RankingRow } from "../types/api";

const years = Array.from({ length: 10 }, (_, index) => 2015 + index);

function getMeta(...metas: Array<ApiMeta | undefined>) {
  return metas.find(Boolean);
}

function formatUsage(value: number | null) {
  return value === null ? "N/A" : `${value.toFixed(1)}%`;
}

function formatRank(value: number | null) {
  return value === null ? "N/A" : `#${value}`;
}

export function RankingsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const selectedYear = searchParams.get("year") ?? "";
  const selectedSource = searchParams.get("source") ?? "";
  const selectedSearch = searchParams.get("search") ?? "";
  const selectedSort = searchParams.get("sort") ?? "language";
  const selectedOrder = searchParams.get("order") ?? "asc";

  const sourcesQuery = useQuery({
    queryKey: ["sources"],
    queryFn: async () => getJSON<DataSource[]>("/sources"),
    ...liveQueryOptions
  });

  const rankingsQuery = useQuery({
    queryKey: ["rankings", selectedYear, selectedSource, selectedSearch, selectedSort, selectedOrder],
    queryFn: async () =>
      getJSON<RankingRow[]>(
        buildPath("/rankings", {
          year: selectedYear,
          source: selectedSource,
          search: selectedSearch,
          sort: selectedSort,
          order: selectedOrder
        })
      ),
    ...liveQueryOptions
  });

  const meta = getMeta(rankingsQuery.data?.meta, sourcesQuery.data?.meta);

  function updateParam(key: string, value: string) {
    const nextParams = new URLSearchParams(searchParams);
    if (value === "") {
      nextParams.delete(key);
    } else {
      nextParams.set(key, value);
    }
    setSearchParams(nextParams, { replace: true });
  }

  function toggleSort(nextSort: string) {
    const nextOrder = selectedSort === nextSort && selectedOrder === "asc" ? "desc" : "asc";
    const nextParams = new URLSearchParams(searchParams);
    nextParams.set("sort", nextSort);
    nextParams.set("order", nextOrder);
    setSearchParams(nextParams, { replace: true });
  }

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Rankings"
        title="Review rankings across major sources"
        description="The rankings table is driven directly from PostgreSQL and refreshes automatically while the dashboard stays open."
      />

      <LiveDataStatus
        meta={meta}
        isFetching={rankingsQuery.isFetching || sourcesQuery.isFetching}
        onRefresh={() => void Promise.all([rankingsQuery.refetch(), sourcesQuery.refetch()])}
      />

      <Panel title="Ranking filters" description="Search, source selection, and sorting all participate in the query key used for polling.">
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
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
            <span className="font-medium text-ink">Source</span>
            <select
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedSource}
              onChange={(event) => updateParam("source", event.target.value)}
            >
              <option value="">All sources</option>
              {(sourcesQuery.data?.data ?? []).map((source) => (
                <option key={source.id} value={source.name}>
                  {source.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-2 text-sm text-slate-700 xl:col-span-2">
            <span className="font-medium text-ink">Search</span>
            <input
              className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-sm text-ink outline-none transition focus:border-slateblue"
              value={selectedSearch}
              onChange={(event) => updateParam("search", event.target.value)}
              placeholder="Search by language name or slug"
            />
          </label>
        </div>
      </Panel>

      {rankingsQuery.isPending && !rankingsQuery.data ? <StateMessage title="Loading ranking data…" body="Fetching stored rankings from the API." /> : null}

      {rankingsQuery.isError ? (
        <StateMessage
          title="Unable to load data. Check that the backend is running."
          body={rankingsQuery.error instanceof Error ? rankingsQuery.error.message : "Ranking data could not be loaded."}
        />
      ) : null}

      {meta?.dataset_status && !meta.dataset_status.has_data ? (
        <StateMessage title="No data has been imported yet." body="Run the importer before expecting ranking rows to appear." />
      ) : null}

      {rankingsQuery.data ? (
        <Panel title="Ranking table" description="No mock rows are shown here. Every value comes from imported ranking records in PostgreSQL.">
          {rankingsQuery.data.data.length === 0 ? (
            <StateMessage title="No ranking rows matched" body="Try a different year, source, or search term." />
          ) : (
            <div className="overflow-x-auto">
              <table className="min-w-full text-left text-sm text-slate-700">
                <thead>
                  <tr className="border-b border-slate-200 text-xs uppercase tracking-[0.18em] text-slate-500">
                    <th className="px-3 py-3">
                      <button type="button" className="font-semibold" onClick={() => toggleSort("language")}>
                        Language
                      </button>
                    </th>
                    <th className="px-3 py-3">
                      <button type="button" className="font-semibold" onClick={() => toggleSort("year")}>
                        Year
                      </button>
                    </th>
                    <th className="px-3 py-3">
                      <button type="button" className="font-semibold" onClick={() => toggleSort("tiobe_rank")}>
                        TIOBE
                      </button>
                    </th>
                    <th className="px-3 py-3">
                      <button type="button" className="font-semibold" onClick={() => toggleSort("redmonk_rank")}>
                        RedMonk
                      </button>
                    </th>
                    <th className="px-3 py-3">
                      <button type="button" className="font-semibold" onClick={() => toggleSort("github_rank")}>
                        GitHub
                      </button>
                    </th>
                    <th className="px-3 py-3">
                      <button type="button" className="font-semibold" onClick={() => toggleSort("stack_overflow_usage_percentage")}>
                        Stack Overflow Usage
                      </button>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {rankingsQuery.data.data.map((row) => (
                    <tr key={`${row.slug}-${row.year}`} className="border-b border-slate-100">
                      <td className="px-3 py-3 font-medium text-ink">{row.language}</td>
                      <td className="px-3 py-3">{row.year}</td>
                      <td className="px-3 py-3">{formatRank(row.tiobe_rank)}</td>
                      <td className="px-3 py-3">{formatRank(row.redmonk_rank)}</td>
                      <td className="px-3 py-3">{formatRank(row.github_rank)}</td>
                      <td className="px-3 py-3">{formatUsage(row.stack_overflow_usage_percentage)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Panel>
      ) : null}
    </div>
  );
}
