# Dataset Status

This project now uses real public-source data in place of the original development-only seed CSVs.

## Selected Datasets

### Stack Overflow Annual Developer Survey
- Selected dataset: official Stack Overflow survey results pages for the `Programming, scripting, and markup languages` question.
- Why this was selected: it is the closest official-public source to the thesis requirement and covers 2015-2024 without relying on fabricated values.
- Original source: Stack Overflow Developer Survey (`2015-2024`).
- Download location: per-year public survey pages under `https://survey.stackoverflow.co/`.
- Years covered in import: 2015-2024.
- Columns used: language label and published usage percentage for all respondents.
- Cleaning performed: normalized naming (`Javascript` -> `JavaScript`, `Bash/Shell/PowerShell` -> `Shell`), filtered out non-language/framework entries, assigned yearly ranks from descending usage percentage.
- Imported into: `developer_usage.csv` and `rankings.csv` with source `Stack Overflow`.
- Limitations: old survey pages vary in HTML structure, so the extractor uses year-specific parsers. Results reflect published aggregates rather than respondent-level raw files.

### TIOBE Index
- Selected dataset: official TIOBE per-language history pages for yearly popularity values, supplemented by the public `toUpperCase78/tiobe-index-ratings` GitHub mirror for machine-readable 2020-2024 annual rank snapshots.
- Why this was selected: official TIOBE pages expose real monthly historical ratings, while TIOBE does not publish a convenient historical bulk CSV for rank snapshots.
- Original source: TIOBE Index.
- Download locations:
  - Official language history pages under `https://www.tiobe.com/tiobe-index/<language>/`.
  - Public mirror for annual CSV snapshots: `https://github.com/toUpperCase78/tiobe-index-ratings`.
- Years covered in popularity import: 2015-2024.
- Years covered in ranking import: 2020-2024.
- Columns used: monthly rating history from official pages; rank and `Ratings(%)` from mirror CSV snapshots.
- Cleaning performed: normalized language names, selected the latest available value in each year for popularity, and used December snapshots for rankings when available (falling back to January if needed).
- Imported into: `popularity.csv` and `rankings.csv` with source `TIOBE`.
- Limitations: machine-readable historical rank coverage is incomplete before 2020, so earlier TIOBE ranking rows are not bulk-imported even though popularity values are available from official per-language history pages.

### GitHub Octoverse / GitHub Activity
- Selected dataset: official GitHub Innovation Graph `languages.csv` for 2020-2024, plus the official 2019 Octoverse report SVG for the older `Top languages over time` rankings.
- Why this was selected: Innovation Graph is the best official machine-readable GitHub language dataset now available; the 2019 Octoverse report still preserves earlier official ranking positions in its accessible SVG paths.
- Original source: GitHub Octoverse and GitHub Innovation Graph.
- Download locations:
  - Innovation Graph CSV: `https://raw.githubusercontent.com/github/innovationgraph/main/data/languages.csv`.
  - Octoverse report: `https://octoverse.github.com/2019/`.
- Years covered in import: 2015-2024.
- Columns used: `num_pushers`, `language`, `language_type`, `year`, and `quarter` from Innovation Graph; top-language SVG line positions from the 2019 Octoverse report.
- Cleaning performed: filtered Innovation Graph to `language_type=programming`, aggregated global Q4 pushers by language, normalized names, and reconstructed 2015-2019 rank order from official SVG line geometry.
- Imported into: `rankings.csv` with source `GitHub`.
- Limitations: GitHub methodology changes between Octoverse report eras and Innovation Graph, so rankings are comparable at a high level but not perfectly identical across the full decade.

### RedMonk Programming Language Rankings
- Selected dataset: official RedMonk January ranking posts for each year 2015-2024.
- Why this was selected: it matches the thesis source directly and provides a stable annual snapshot without relying on copies.
- Original source: RedMonk Programming Language Rankings.
- Download location: official posts on `https://redmonk.com/sogrady/`.
- Years covered in import: 2015-2024.
- Columns used: published rank list from each January post.
- Cleaning performed: extracted the ranking block, normalized naming, preserved ties where RedMonk published them.
- Imported into: `rankings.csv` with source `RedMonk`.
- Limitations: RedMonk reflects a composite of GitHub and Stack Overflow discussion/activity rather than direct usage or demand.

### Technology Job Postings
- Selected dataset: public raw GitHub mirror of the Kaggle `arshkon/linkedin-job-postings` dataset (`LinkedIn Job Postings (2023-2024)`).
- Why this was selected: among the publicly reachable options reviewed, it best matches the thesis scope by covering real LinkedIn postings across 2023-2024 while preserving salary, experience, and posting-text fields needed for language-demand extraction.
- Original source: Kaggle `arshkon/linkedin-job-postings` (`LinkedIn Job Postings (2023-2024)`).
- Download location: `https://media.githubusercontent.com/media/Ryungje/DATA607/refs/heads/main/Project%203/LinkedIn%20Job%20Postings/postings.csv`.
- Years covered in import: 2024-2024.
- Columns used: `title`, `description`, `skills_desc`, `formatted_experience_level`, `listed_time`, `original_listed_time`, `min_salary`, `max_salary`, `normalized_salary`, and `currency`.
- Cleaning performed: filtered to tech-role postings by title/description keywords, matched programming languages from posting text, normalized annual salary fields to USD where available, and aggregated counts by language/year/experience level.
- Approximate posting counts retained after filtering by year: 2024: 27218.
- Imported into: `job_demand.csv` with source `Job Postings`.
- Limitations: this source is LinkedIn-centric rather than a blended LinkedIn/Indeed export, the mirrored file is a public redistribution rather than the original Kaggle download endpoint, the dataset is US-heavy, and language demand is inferred from posting text rather than an explicit normalized skills table. Although the upstream dataset is described as `2023-2024`, the retained rows for this project's tech-language aggregation fell in 2024.

## Supportive Thesis Sources Not Imported
- JetBrains Developer Ecosystem reports and other narrative industry reports are cited by the thesis, but they are not imported because the current project schema is built around yearly popularity/ranking/usage/job-demand records rather than narrative or survey commentary.

## Development-Only Data Policy
- No sample, mock, or fabricated rows are used in the generated CSVs produced by `scripts/prepare_real_datasets.py`.
