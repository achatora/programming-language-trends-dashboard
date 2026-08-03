import { render, screen } from "@testing-library/react";
import type { JSX } from "react";
import { describe, expect, it } from "vitest";
import { AppErrorBoundary } from "./AppErrorBoundary";

function BrokenPanel(): JSX.Element {
  throw new Error("boom");
}

describe("AppErrorBoundary", () => {
  it("shows a fallback instead of leaving the app blank", () => {
    const originalError = console.error;
    console.error = () => undefined;

    try {
      render(
        <AppErrorBoundary>
          <BrokenPanel />
        </AppErrorBoundary>
      );

      expect(screen.getByText("The dashboard hit a rendering problem.")).toBeInTheDocument();
      expect(screen.getByText(/Refresh the page to try again/i)).toBeInTheDocument();
    } finally {
      console.error = originalError;
    }
  });
});
