import type { ErrorInfo, ReactNode } from "react";
import { Component } from "react";

type AppErrorBoundaryProps = {
  children: ReactNode;
};

type AppErrorBoundaryState = {
  hasError: boolean;
};

export class AppErrorBoundary extends Component<AppErrorBoundaryProps, AppErrorBoundaryState> {
  state: AppErrorBoundaryState = {
    hasError: false
  };

  static getDerivedStateFromError() {
    return { hasError: true };
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    console.error("Application render failed", error, errorInfo);
  }

  render() {
    if (this.state.hasError) {
      return (
        <main className="flex min-h-screen items-center justify-center bg-slate-950 px-6 py-10 text-white">
          <div className="w-full max-w-xl rounded-[2rem] border border-white/10 bg-white/5 p-8 shadow-2xl backdrop-blur">
            <p className="text-sm font-semibold uppercase tracking-[0.22em] text-slate-300">Application Error</p>
            <h1 className="mt-3 font-display text-3xl font-bold">The dashboard hit a rendering problem.</h1>
            <p className="mt-4 text-sm leading-7 text-slate-200">
              Refresh the page to try again. If the screen keeps going dark after navigation, the route has failed safely instead of
              leaving the site blank.
            </p>
          </div>
        </main>
      );
    }

    return this.props.children;
  }
}
