package controllers

import (
	"database/sql"
	"expenses/config"
	"expenses/middleware"
	"expenses/models"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/sessions"
)

func EditExpense(db *sql.DB, store *sessions.CookieStore, w http.ResponseWriter, r *http.Request) {
	// Получаем ID авторизованного пользователя
	userID, ok := middleware.CurrentUserID(store, r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Загружаем расход
	loadExpense := func(id int) (models.EditExpenseData, error) {
		expense, err := config.GetExpenseByID(db, id, userID)
		if err != nil {
			return models.EditExpenseData{}, err
		}

		parsedDate, err := time.Parse(time.RFC3339, expense.Date)
		if err == nil {
			expense.Date = parsedDate.Format("2006-01-02")
		}

		categories, err := config.GetCategory(db)
		if err != nil {
			return models.EditExpenseData{}, err
		}

		return models.EditExpenseData{
			Expense:    expense,
			Categories: categories,
			AmountValue: strconv.Itoa(expense.Amount),
		}, nil
	}

	// Отображаем форму с ошибкой
	showError := func(data models.EditExpenseData, message string) {
		data.Error = message

		tmpl, err := template.ParseFiles("./web/layout.html", "./web/edit.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
		}
	}

	switch r.Method {
	case http.MethodGet:
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || id <= 0 {
			http.Error(w, "Некорректный ID", http.StatusBadRequest)
			return
		}

		data, err := loadExpense(id)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Расход не найден", http.StatusNotFound)
				return
			}
			http.Error(w, "Не удалось загрузить расход", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("./web/layout.html", "./web/edit.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}

		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		id, err := strconv.Atoi(r.FormValue("id"))
		if err != nil || id <= 0 {
			http.Error(w, "Некорректный ID", http.StatusBadRequest)
			return
		}

		// Проверяем, что расход принадлежит текущему пользователю
		data, err := loadExpense(id)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Расход не найден", http.StatusNotFound)
				return
			}
			http.Error(w, "Не удалось загрузить расход", http.StatusInternalServerError)
			return
		}

		// Получаем введённые данные
		description := strings.TrimSpace(r.FormValue("description"))
		amountStr := r.FormValue("amount")
		date := r.FormValue("date")
		categoryStr := r.FormValue("category_id")

		// Сохраняем введённую сумму
		data.AmountValue = amountStr

		// Сохраняем введённые значения для повторного отображения
		data.Expense.Description = description
		data.Expense.Date = date

		categoryID, categoryErr := strconv.Atoi(categoryStr)
		if categoryErr == nil {
			data.Expense.CategoryID = categoryID
		}

		// Проверяем название
		if description == "" {
			showError(data, "Введите название расхода")
			return
		}

		// Проверяем сумму
		amount, err := strconv.Atoi(amountStr)
		if err != nil || amount <= 0 {
			showError(data, "Сумма должна быть положительным числом")
			return
		}
		data.Expense.Amount = amount

		// Проверяем дату
		if _, err := time.Parse("2006-01-02", date); err != nil {
			showError(data, "Укажите корректную дату")
			return
		}

		// Проверяем категорию
		if categoryErr != nil || categoryID <= 0 {
			showError(data, "Выберите категорию")
			return
		}

		// Проверяем существование категории
		var exists bool
		err = db.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM categories WHERE id = ?)",
			categoryID,
		).Scan(&exists)

		if err != nil {
			http.Error(w, "Ошибка проверки категории", http.StatusInternalServerError)
			return
		}

		if !exists {
			showError(data, "Выбранная категория не существует")
			return
		}

		// Обновляем расход текущего пользователя
		err = config.UpdateExpense(db, id, userID, description, amount, date, categoryID)
		if err != nil {
			http.Error(w, "Не удалось обновить данные", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}
