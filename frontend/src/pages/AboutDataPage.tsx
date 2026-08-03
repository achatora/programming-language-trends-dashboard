import { PageHeader } from "../components/PageHeader";
import { Panel } from "../components/Panel";

const sourceNotes = [
  "TIOBE reflects search interest and general visibility rather than direct production usage.",
  "Stack Overflow usage measures self-reported developer adoption and can reflect survey-sample bias.",
  "GitHub activity captures repository and contribution behavior, which skews toward open-source development.",
  "Job-demand datasets measure employer requirements and can lag actual technology adoption."
];

const limitations = [
  "Different sources measure different concepts and should not be merged into a single scientific score.",
  "Sample development data in this repository is intentionally small and must be replaced for final thesis analysis.",
  "Missing values stay visible as missing rather than being replaced with zeros.",
  "Labor-market data may cover fewer years than popularity and usage datasets."
];

export function AboutDataPage() {
  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow="Methodology"
        title="About the data and its limits"
        description="This page summarizes the thesis methodology without copying large sections verbatim, making the source differences and analysis constraints easy to explain during a project presentation."
      />

      <Panel title="Represented sources" description="Each source captures a different angle of language adoption.">
        <ul className="space-y-3 text-sm leading-6 text-slate-700">
          {sourceNotes.map((item) => (
            <li key={item} className="rounded-2xl bg-slate-50 px-4 py-3">
              {item}
            </li>
          ))}
        </ul>
      </Panel>

      <Panel title="Limitations" description="These constraints come directly from the thesis methodology and the nature of secondary datasets.">
        <ul className="space-y-3 text-sm leading-6 text-slate-700">
          {limitations.map((item) => (
            <li key={item} className="rounded-2xl bg-slate-50 px-4 py-3">
              {item}
            </li>
          ))}
        </ul>
      </Panel>
    </div>
  );
}

