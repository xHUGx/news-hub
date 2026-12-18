package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"news-hub/internal/domain"
	"news-hub/internal/service"
	"news-hub/web"
	"strconv"
	"strings"
)

type ctxKey string

const userIDKey ctxKey = "userID"

type Handler struct {
	auth      *service.AuthService
	news      *service.NewsService
	wsHandler http.HandlerFunc
}

func NewHandler(auth *service.AuthService, news *service.NewsService, wsHandler http.HandlerFunc) *Handler {
	return &Handler{
		auth:      auth,
		news:      news,
		wsHandler: wsHandler,
	}
}

// RegisterRoutes связывает URL-пути с методами хендлера
func (h *Handler) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	//Статический маршрут
	mux.Handle("/", http.FileServer(http.FS(web.Files)))

	//Публичные маршруты (без токена)
	mux.HandleFunc("POST /api/register", h.handleRegister)
	mux.HandleFunc("POST /api/login", h.handleLogin)
	mux.HandleFunc("GET /ws", h.wsHandler)

	//Приватные маршруты (через Middleware токен)
	mux.Handle("POST /api/tabs", h.authMiddleware(http.HandlerFunc(h.handleCreateTab)))
	mux.Handle("GET /api/tabs", h.authMiddleware(http.HandlerFunc(h.handleGetTabs)))
	mux.Handle("POST /api/tabs/{id}/sources", h.authMiddleware(http.HandlerFunc(h.handleCreateSource)))
	mux.Handle("GET /api/tabs/{id}/articles", h.authMiddleware(http.HandlerFunc(h.handleGetTabNews)))
	mux.Handle("GET /api/tabs/{id}/sources", h.authMiddleware(http.HandlerFunc(h.handleGetTabSources)))
	mux.Handle("GET /api/articles/{id}", h.authMiddleware(http.HandlerFunc(h.handleGetArticle)))
	mux.Handle("DELETE /api/tabs/{id}", h.authMiddleware(http.HandlerFunc(h.handleDeleteTab)))
	mux.Handle("DELETE /api/sources/{id}", h.authMiddleware(http.HandlerFunc(h.handleDeleteSource)))
	mux.Handle("PUT /api/sources/{id}", h.authMiddleware(http.HandlerFunc(h.handleUpdateSource)))

	return mux
}

// authMiddleware проверяет Bearer-токен и кладёт userID в контекст
func (h *Handler) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeError(w, http.StatusUnauthorized, "missing or invalid authorization header")
			return
		}

		userID, err := h.auth.ParseToken(parts[1])
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	user, err := h.auth.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid password of login")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	user, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeError(w, http.StatusUnauthorized, "invalid credentials")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) handleCreateTab(w http.ResponseWriter, r *http.Request) {
	//Достаем ID авторизированного пользователя из контекста
	userID := r.Context().Value(userIDKey).(int64)

	var req struct {
		Title    string `json:"title"`
		Position int    `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	tab, err := h.news.CreateTab(r.Context(), userID, req.Title, req.Position)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tab)
}

func (h *Handler) handleDeleteTab(w http.ResponseWriter, r *http.Request) {
	//Достаем ID авторизированного пользователя из контекста
	userID := r.Context().Value(userIDKey).(int64)
	tabID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tab id")
		return
	}
	err = h.news.DeleteTab(r.Context(), userID, tabID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "tab not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, "permission denied")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleDeleteSource(w http.ResponseWriter, r *http.Request) {
	//Достаем ID авторизированного пользователя из контекста
	userID := r.Context().Value(userIDKey).(int64)
	sourceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tab id")
		return
	}
	err = h.news.DeleteSource(r.Context(), userID, sourceID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "source not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, "permission denied")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleUpdateSource(w http.ResponseWriter, r *http.Request) {
	//Достаем ID авторизированного пользователя из контекста
	userID := r.Context().Value(userIDKey).(int64)
	sourceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tab id")
		return
	}
	var req struct {
		Name    string `json:"name"`
		FeedURL string `json:"feed_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	source, err := h.news.UpdateSource(r.Context(), userID, sourceID, req.Name, req.FeedURL)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "source not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, "permission denied")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, source)
}

func (h *Handler) handleGetTabs(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	tabs, err := h.news.GetUserTabs(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "tab not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, "permission denied")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, tabs)
}

func (h *Handler) handleCreateSource(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)
	tabID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tab id")
		return
	}
	var req struct {
		Name    string `json:"name"`
		FeedURL string `json:"feed_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	source, err := h.news.AddSource(r.Context(), userID, tabID, req.Name, req.FeedURL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, source)
}

func (h *Handler) handleGetTabNews(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)
	tabID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tab id")
		return
	}
	articles, err := h.news.GetTabArticles(r.Context(), userID, tabID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "tab not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, "permission denied")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

func (h *Handler) handleGetTabSources(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)
	tabID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tab id")
		return
	}
	sources, err := h.news.GetTabSources(r.Context(), userID, tabID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "tab not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, "permission denied")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, sources)
}

func (h *Handler) handleGetArticle(w http.ResponseWriter, r *http.Request) {
	articleID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid article id")
		return
	}
	article, err := h.news.GetArticle(r.Context(), articleID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, "article not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, article)
}

// Стандартные хелперы для JSON-ответов (бойлерплейт)
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
