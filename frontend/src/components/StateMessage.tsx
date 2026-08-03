type StateMessageProps = {
  title: string;
  body: string;
};

export function StateMessage({ title, body }: StateMessageProps) {
  return (
    <div className="rounded-2xl border border-dashed border-slate-300 bg-slate-50 px-5 py-8 text-center">
      <p className="font-display text-lg font-semibold text-ink">{title}</p>
      <p className="mx-auto mt-2 max-w-2xl text-sm leading-6 text-slate-600">{body}</p>
    </div>
  );
}

