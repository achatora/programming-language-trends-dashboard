type PageHeaderProps = {
  eyebrow: string;
  title: string;
  description: string;
};

export function PageHeader({ eyebrow, title, description }: PageHeaderProps) {
  return (
    <header className="space-y-3">
      <p className="text-sm font-semibold uppercase tracking-[0.22em] text-slateblue">{eyebrow}</p>
      <div className="space-y-2">
        <h1 className="font-display text-3xl font-bold text-ink sm:text-4xl">{title}</h1>
        <p className="max-w-3xl text-sm leading-6 text-slate-600 sm:text-base">{description}</p>
      </div>
    </header>
  );
}

