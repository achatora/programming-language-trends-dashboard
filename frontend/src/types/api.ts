export type SummaryCard = {
  label: string;
  value: string;
  context: string;
  source?: string;
};

export type DatasetStatus = {
  label: string;
  is_sample: boolean;
  has_data: boolean;
  latest_import_at?: string;
  language_count: number;
  source_count: number;
  popularity_record_count: number;
  ranking_record_count: number;
  job_demand_record_count: number;
  developer_usage_record_count: number;
};

export type ApiMeta = {
  last_updated_at?: string;
  refresh_interval_seconds?: number;
  dataset_status?: DatasetStatus;
  source?: string;
  start_year?: number;
  end_year?: number;
  languages?: string[];
  count?: number;
  region?: string;
  sort?: string;
  order?: string;
};

export type Language = {
  id: number;
  name: string;
  slug: string;
  category: string;
};

export type DataSource = {
  id: number;
  name: string;
  description: string;
  measurement_type: string;
};

export type TrendPoint = {
  language: string;
  slug: string;
  year: number;
  value: number | null;
  source: string;
};

export type GrowthMetric = {
  language: string;
  slug: string;
  source: string;
  first_year: number;
  last_year: number;
  first_value: number | null;
  last_value: number | null;
  growth_rate: number | null;
};

export type JobDemandBar = {
  language: string;
  slug: string;
  year: number;
  job_postings: number;
};

export type DashboardResponse = {
  cards: SummaryCard[];
  top_languages: TrendPoint[];
  popularity_over_time: TrendPoint[];
  fastest_growing: GrowthMetric[];
  highest_job_demand: JobDemandBar[];
  last_updated_at?: string;
  dataset_status: DatasetStatus;
};

export type ComparisonMetric = {
  label: string;
  first_value?: number | null;
  second_value?: number | null;
  first_display: string;
  second_display: string;
  lower_is_better: boolean;
};

export type ComparisonResponse = {
  first: Language;
  second: Language;
  metrics: ComparisonMetric[];
  trend_series: TrendPoint[];
  summary: string;
};

export type RankingRow = {
  language: string;
  slug: string;
  year: number;
  tiobe_rank: number | null;
  redmonk_rank: number | null;
  github_rank: number | null;
  stack_overflow_usage_percentage: number | null;
};

export type JobDemandRow = {
  language: string;
  slug: string;
  year: number;
  region: string;
  industry_sector: string;
  experience_level: string;
  job_postings: number;
  salary_min_usd: number | null;
  salary_max_usd: number | null;
  developer_usage_percentage: number | null;
  demand_to_usage_ratio: number | null;
};
