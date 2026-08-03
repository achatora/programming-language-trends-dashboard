CREATE TABLE IF NOT EXISTS languages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    category TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS data_sources (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL,
    measurement_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS popularity_records (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_id BIGINT NOT NULL REFERENCES languages(id) ON DELETE CASCADE,
    source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK (year BETWEEN 2015 AND 2024),
    value NUMERIC(10,2) NOT NULL CHECK (value >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(language_id, source_id, year)
);

CREATE TABLE IF NOT EXISTS ranking_records (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_id BIGINT NOT NULL REFERENCES languages(id) ON DELETE CASCADE,
    source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK (year BETWEEN 2015 AND 2024),
    rank INTEGER CHECK (rank > 0),
    usage_percentage NUMERIC(10,2) CHECK (usage_percentage >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(language_id, source_id, year)
);

CREATE TABLE IF NOT EXISTS job_demand_records (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_id BIGINT NOT NULL REFERENCES languages(id) ON DELETE CASCADE,
    source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK (year BETWEEN 2015 AND 2024),
    region TEXT NOT NULL,
    industry_sector TEXT NOT NULL DEFAULT 'General',
    experience_level TEXT NOT NULL DEFAULT 'Not Specified',
    job_postings INTEGER NOT NULL CHECK (job_postings >= 0),
    salary_min_usd NUMERIC(12,2) CHECK (salary_min_usd >= 0),
    salary_max_usd NUMERIC(12,2) CHECK (salary_max_usd >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(language_id, source_id, year, region, industry_sector, experience_level)
);

CREATE TABLE IF NOT EXISTS developer_usage_records (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_id BIGINT NOT NULL REFERENCES languages(id) ON DELETE CASCADE,
    source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK (year BETWEEN 2015 AND 2024),
    region TEXT NOT NULL DEFAULT 'Global',
    usage_percentage NUMERIC(10,2) NOT NULL CHECK (usage_percentage >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(language_id, source_id, year, region)
);

CREATE INDEX IF NOT EXISTS idx_languages_slug ON languages(slug);
CREATE INDEX IF NOT EXISTS idx_popularity_records_year ON popularity_records(year);
CREATE INDEX IF NOT EXISTS idx_popularity_records_source_id ON popularity_records(source_id);
CREATE INDEX IF NOT EXISTS idx_popularity_records_language_id ON popularity_records(language_id);
CREATE INDEX IF NOT EXISTS idx_ranking_records_year ON ranking_records(year);
CREATE INDEX IF NOT EXISTS idx_ranking_records_source_id ON ranking_records(source_id);
CREATE INDEX IF NOT EXISTS idx_job_demand_records_year ON job_demand_records(year);
CREATE INDEX IF NOT EXISTS idx_job_demand_records_region ON job_demand_records(region);
CREATE INDEX IF NOT EXISTS idx_developer_usage_records_year ON developer_usage_records(year);
