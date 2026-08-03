import type { ApiMeta } from "../types/api";

type LiveDataStatusProps = {
  meta?: ApiMeta;
  isFetching: boolean;
  onRefresh: () => void;
};

function formatLastUpdated(value?: string) {
  if (!value) {
    return "Waiting for first import";
  }

  return new Intl.DateTimeFormat(undefined, {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit"
  }).format(new Date(value));
}

export function LiveDataStatus({ meta, isFetching, onRefresh }: LiveDataStatusProps) {
  const refreshInterval = meta?.refresh_interval_seconds ?? 15;
  const datasetStatus = meta?.dataset_status;

  return (
    <div className="space-y-3">
      <div className="flex flex-col gap-3 rounded-2xl border border-slate-200/80 bg-white px-4 py-3 text-sm text-slate-600 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <p className="font-medium text-ink">{isFetching ? "Refreshing..." : "Live updates enabled"}</p>
          <p>Last updated: {formatLastUpdated(meta?.last_updated_at)}</p>
          <p>Refreshes every {refreshInterval} seconds</p>
        </div>
        <button
          type="button"
          className="rounded-full border border-slate-200 px-4 py-2 text-sm font-medium text-ink transition hover:border-slateblue hover:text-slateblue disabled:cursor-not-allowed disabled:opacity-60"
          onClick={onRefresh}
          disabled={isFetching}
        >
          Refresh now
        </button>
      </div>

      {datasetStatus?.is_sample ? (
        <div className="rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-6 text-amber-900">
          Sample data currently shown. Replace the repository CSV files with thesis datasets before treating these results as final analysis.
        </div>
      ) : null}
    </div>
  );
}
