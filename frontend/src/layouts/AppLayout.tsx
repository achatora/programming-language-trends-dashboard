import { NavLink, Outlet } from "react-router-dom";

const links = [
  { to: "/dashboard", label: "Dashboard" },
  { to: "/trends", label: "Trends" },
  { to: "/rankings", label: "Rankings" },
  { to: "/compare", label: "Comparison" },
  { to: "/job-demand", label: "Job Demand" },
  { to: "/about-data", label: "About the Data" }
];

export function AppLayout() {
  return (
    <div className="min-h-screen">
      <div className="mx-auto flex min-h-screen max-w-7xl flex-col gap-6 px-4 py-5 sm:px-6 lg:flex-row lg:px-8">
        <aside className="rounded-[2rem] border border-slate-200/70 bg-panel p-5 shadow-panel lg:w-72 lg:shrink-0">
          <div className="space-y-3">
            <p className="text-sm font-semibold uppercase tracking-[0.22em] text-slateblue">Engineering Thesis</p>
            <div>
              <h1 className="font-display text-2xl font-bold text-ink">Programming Language Trends Dashboard</h1>
              <p className="mt-2 text-sm leading-6 text-slate-600">
                Explore popularity, adoption, rankings, and employer demand from a thesis-sized analytics project.
              </p>
            </div>
          </div>

          <nav className="mt-8 space-y-2">
            {links.map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                className={({ isActive }) =>
                  [
                    "block rounded-2xl px-4 py-3 text-sm font-medium transition",
                    isActive ? "bg-ink text-white" : "text-slate-700 hover:bg-slate-100"
                  ].join(" ")
                }
              >
                {link.label}
              </NavLink>
            ))}
          </nav>
        </aside>

        <main className="flex-1 pb-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}

