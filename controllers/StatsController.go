package controllers

import (
    "database/sql"
    "encoding/json"
    "expenses/config"
	"expenses/models"
    "expenses/middleware"
    "net/http"
    "strconv"
    "time"
	"html/template"

    "github.com/gorilla/sessions"
)

// Ошибка API
type APIError struct {
    Error string `json:"error"`
}

// Статистика по категориям
func CategoryStatsHandler(db *sql.DB, store *sessions.CookieStore) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            writeJSONError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
            return
        }

        userID, ok := middleware.CurrentUserID(store, r)
        if !ok {
            writeJSONError(w, "Необходима авторизация", http.StatusUnauthorized)
            return
        }

        dateFrom := r.URL.Query().Get("from")
        dateTo := r.URL.Query().Get("to")

        if dateFrom != "" {
            if _, err := time.Parse("2006-01-02", dateFrom); err != nil {
                writeJSONError(w, "Неверная начальная дата", http.StatusBadRequest)
                return
            }
        }

        if dateTo != "" {
            if _, err := time.Parse("2006-01-02", dateTo); err != nil {
                writeJSONError(w, "Неверная конечная дата", http.StatusBadRequest)
                return
            }
        }

        if dateFrom != "" && dateTo != "" && dateFrom > dateTo {
            writeJSONError(w, "Начальная дата позже конечной", http.StatusBadRequest)
            return
        }

        stats, err := config.GetCategoryStats(db, userID, dateFrom, dateTo)
        if err != nil {
            writeJSONError(w, "Ошибка получения статистики", http.StatusInternalServerError)
            return
        }

        if stats == nil {
            stats = []models.CategoryStat{}
        }

        w.Header().Set("Content-Type", "application/json; charset=utf-8")
        json.NewEncoder(w).Encode(stats)
    }
}

// Статистика по месяцам
func MonthlyStatsHandler(db *sql.DB, store *sessions.CookieStore) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            writeJSONError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
            return
        }

        userID, ok := middleware.CurrentUserID(store, r)
        if !ok {
            writeJSONError(w, "Необходима авторизация", http.StatusUnauthorized)
            return
        }

        year := r.URL.Query().Get("year")

        if year == "" {
            year = time.Now().Format("2006")
        }

        yearNumber, err := strconv.Atoi(year)
        if err != nil || yearNumber < 1900 || yearNumber > 9999 {
            writeJSONError(w, "Неверно указан год", http.StatusBadRequest)
            return
        }

        stats, err := config.GetMonthlyStats(db, userID, year)
        if err != nil {
            writeJSONError(w, "Ошибка получения статистики", http.StatusInternalServerError)
            return
        }

        if stats == nil {
            stats = []models.MonthlyStat{}
        }

        w.Header().Set("Content-Type", "application/json; charset=utf-8")
        json.NewEncoder(w).Encode(stats)
    }
}

// Отправка JSON-ошибки
func writeJSONError(w http.ResponseWriter, message string, status int) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(APIError{
        Error: message,
    })
}


// Открытие страницы статистики
func StatsPageHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
        return
    }

    tmpl, err := template.ParseFiles(
        "./web/layout.html",
        "./web/stats.html",
    )

    if err != nil {
        http.Error(w, "Ошибка загрузки страницы статистики", http.StatusInternalServerError)
        return
    }

    err = tmpl.ExecuteTemplate(w, "layout", nil)
    if err != nil {
        http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
        return
    }
}

