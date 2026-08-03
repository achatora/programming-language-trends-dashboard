import type { SummaryCard } from "../types/api";

export function StatCard({ label, value, context, source }: SummaryCard) {
  return (
    <article className="rounded-3xl border border-slate-200/70 bg-panel p-5 shadow-panel">
      <div className="flex items-start justify-between gap-4">
        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">{label}</p>
          <p className="font-display text-3xl font-bold text-ink">{value}</p>
        </div>
        {source ? (
          <span className="rounded-full bg-accent/10 px-3 py-1 text-xs font-semibold text-accent">
            {source}
          </span>
        ) : null}
      </div>
      <p className="mt-3 text-sm leading-6 text-slate-600">{context}</p>
    </article>
  );
}

