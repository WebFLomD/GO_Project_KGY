package controllers

import (
	"database/sql"
	"encoding/csv"
	"expenses/config"
	"expenses/middleware"
	"net/http"
	"time"
	"strconv"
	"fmt"
	"github.com/gorilla/sessions"
)

// Экспорт расходов в CSV
func ExportExpenses(db *sql.DB, store *sessions.CookieStore, w http.ResponseWriter, r *http.Request) {
	// Проверяем авторизацию
	userID, ok := middleware.CurrentUserID(store, r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Получаем параметры фильтрации
	category := r.URL.Query().Get("category")
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("to")

	// Получаем расходы текущего пользователя
	expenses, err := config.GetExpenses(db, userID, category, dateFrom, dateTo)
	if err != nil {
		http.Error(w, "Не удалось экспортировать расходы", http.StatusInternalServerError)
		return
	}

	// Настраиваем скачивание файла
	filename := "expenses_" + time.Now().Format("2006-01-02") + ".csv"

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	// Добавляем BOM для корректного отображения кириллицы в Excel
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	// Создаём CSV
	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Заголовки таблицы
	writer.Write([]string{"Дата", "Название", "Сумма", "Категория"})

	// Записываем расходы
	for _, expense := range expenses {
		date := expense.Date

		parsedDate, err := time.Parse(time.RFC3339, expense.Date)

		if err != nil {
			fmt.Println("Ошибка преобразования:", err)
		} else {
			date = parsedDate.Format("2006-01-02")
		}

		writer.Write([]string{
			date,
			expense.Description,
			strconv.Itoa(expense.Amount),
			expense.CategoryName,
		})
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		// После начала отправки CSV уже нельзя корректно заменить ответ страницей ошибки.
		return
	}
}
