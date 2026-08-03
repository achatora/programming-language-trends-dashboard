import type { PropsWithChildren, ReactNode } from "react";

type PanelProps = PropsWithChildren<{
  title: string;
  description?: string;
  action?: ReactNode;
}>;

export function Panel({ title, description, action, children }: PanelProps) {
  return (
    <section className="rounded-[2rem] border border-slate-200/70 bg-panel p-5 shadow-panel sm:p-6">
      <div className="mb-5 flex flex-col gap-3 border-b border-slate-200 pb-4 sm:flex-row sm:items-end sm:justify-between">
        <div className="space-y-1">
          <h2 className="font-display text-xl font-semibold text-ink">{title}</h2>
          {description ? <p className="text-sm leading-6 text-slate-600">{description}</p> : null}
        </div>
        {action}
      </div>
      {children}
    </section>
  );
}

