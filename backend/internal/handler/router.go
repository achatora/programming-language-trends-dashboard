package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"programming-language-trends/backend/internal/repository"
	"programming-language-trends/backend/internal/response"
	"programming-language-trends/backend/internal/service"
)

const refreshIntervalSeconds = 15

type Handler struct {
	db       *pgxpool.Pool
	repo     *repository.Repository
	services *service.AnalyticsService
}

func New(db *pgxpool.Pool) *Handler {
	repo := repository.New(db)
	return &Handler{
		db:       db,
		repo:     repo,
		services: service.NewAnalyticsService(repo),
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/dashboard", h.dashboard)
	mux.HandleFunc("GET /api/languages", h.languages)
	mux.HandleFunc("GET /api/languages/{slug}", h.languageDetail)
	mux.HandleFunc("GET /api/trends", h.trends)
	mux.HandleFunc("GET /api/rankings", h.rankings)
	mux.HandleFunc("GET /api/job-demand", h.jobDemand)
	mux.HandleFunc("GET /api/compare", h.compare)
	mux.HandleFunc("GET /api/sources", h.sources)
	mux.HandleFunc("/", h.notFound)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := "ok"
	if err := h.db.Ping(ctx); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "database_unavailable", "database health check failed")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"status": status,
	}, map[string]any{
		"service": "programming-language-trends-api",
	})
}

func (h *Handler) notFound(w http.ResponseWriter, r *http.Request) {
	response.Error(w, http.StatusNotFound, "not_found", "resource not found")
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	source := parseSource(r.URL.Query().Get("source"), "TIOBE")
	data, err := h.services.Dashboard(r.Context(), source)
	if err != nil {
		writeError(w, err)
		return
	}

	datasetStatus, lastUpdatedAt, err := h.repo.CurrentDatasetStatus(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	data.LastUpdatedAt = lastUpdatedAt
	data.DatasetStatus = datasetStatus

	meta, err := h.responseMeta(r.Context(), sourceMeta(source))
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, data, meta)
}

func (h *Handler) languages(w http.ResponseWriter, r *http.Request) {
	languages, err := h.repo.ListLanguages(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"count": len(languages),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, languages, meta)
}

func (h *Handler) languageDetail(w http.ResponseWriter, r *http.Request) {
	source := parseSource(r.URL.Query().Get("source"), "TIOBE")
	startYear, endYear, err := parseYearRange(r)
	if err != nil {
		writeError(w, err)
		return
	}

	data, err := h.services.LanguageDetail(r.Context(), r.PathValue("slug"), source, startYear, endYear)
	if err != nil {
		writeError(w, err)
		return
	}

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"source":     source,
		"start_year": startYear,
		"end_year":   endYear,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, data, meta)
}

func (h *Handler) trends(w http.ResponseWriter, r *http.Request) {
	languages, err := parseLanguagesParam(r.URL.Query().Get("languages"))
	if err != nil {
		writeError(w, err)
		return
	}

	startYear, endYear, err := parseYearRange(r)
	if err != nil {
		writeError(w, err)
		return
	}

	source := parseSource(r.URL.Query().Get("source"), "TIOBE")
	series, err := h.repo.TrendSeries(r.Context(), languages, source, startYear, endYear)
	if err != nil {
		writeError(w, err)
		return
	}

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"source":     source,
		"start_year": startYear,
		"end_year":   endYear,
		"languages":  languages,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, series, meta)
}

func (h *Handler) rankings(w http.ResponseWriter, r *http.Request) {
	year, err := parseYearParam(r.URL.Query().Get("year"), "year", nil)
	if err != nil {
		writeError(w, err)
		return
	}

	source := parseSource(r.URL.Query().Get("source"), "")
	search := r.URL.Query().Get("search")
	sortKey := parseSource(r.URL.Query().Get("sort"), "language")
	order := parseSortOrder(r.URL.Query().Get("order"))

	rows, err := h.repo.Rankings(r.Context(), year, source, search)
	if err != nil {
		writeError(w, err)
		return
	}

	repository.SortRankings(rows, sortKey, order)

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"count":  len(rows),
		"source": source,
		"sort":   sortKey,
		"order":  order,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, rows, meta)
}

func (h *Handler) jobDemand(w http.ResponseWriter, r *http.Request) {
	year, err := parseYearParam(r.URL.Query().Get("year"), "year", nil)
	if err != nil {
		writeError(w, err)
		return
	}

	region := parseSource(r.URL.Query().Get("region"), "")
	rows, err := h.repo.JobDemandRows(r.Context(), year, region)
	if err != nil {
		writeError(w, err)
		return
	}

	for index := range rows {
		if rows[index].DeveloperUsagePct != nil {
			rows[index].Ratio = service.DemandToUsageRatio(rows[index].JobPostings, *rows[index].DeveloperUsagePct)
		}
	}

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"count":  len(rows),
		"region": region,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, rows, meta)
}

func (h *Handler) compare(w http.ResponseWriter, r *http.Request) {
	first := r.URL.Query().Get("first")
	second := r.URL.Query().Get("second")
	if first == "" || second == "" {
		writeError(w, queryValidationError{
			code:    "invalid_query_parameter",
			message: "first and second language slugs are required",
		})
		return
	}

	startYear, endYear, err := parseYearRange(r)
	if err != nil {
		writeError(w, err)
		return
	}

	source := parseSource(r.URL.Query().Get("source"), "TIOBE")
	data, err := h.services.Compare(r.Context(), first, second, source, startYear, endYear)
	if err != nil {
		writeError(w, err)
		return
	}

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"source":     source,
		"start_year": startYear,
		"end_year":   endYear,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, data, meta)
}

func (h *Handler) sources(w http.ResponseWriter, r *http.Request) {
	sources, err := h.repo.ListSources(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	meta, err := h.responseMeta(r.Context(), map[string]any{
		"count": len(sources),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, sources, meta)
}

func (h *Handler) responseMeta(ctx context.Context, extras map[string]any) (map[string]any, error) {
	datasetStatus, lastUpdatedAt, err := h.repo.CurrentDatasetStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("response metadata: %w", err)
	}

	meta := map[string]any{
		"last_updated_at":          lastUpdatedAt,
		"refresh_interval_seconds": refreshIntervalSeconds,
		"dataset_status":           datasetStatus,
	}
	for key, value := range extras {
		meta[key] = value
	}
	return meta, nil
}

func sourceMeta(source string) map[string]any {
	return map[string]any{
		"source": source,
	}
}
