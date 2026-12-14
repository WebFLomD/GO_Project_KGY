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

type AdditionPageData struct {
	Categories  []models.Category
	Description string
	Amount      string
	Date        string
	CategoryID  int
	Error       string
}

func ActionAddition(db *sql.DB, store *sessions.CookieStore, w http.ResponseWriter, r *http.Request) {
	// Получаем ID авторизованного пользователя
	userID, ok := middleware.CurrentUserID(store, r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// GET
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("./web/layout.html", "./web/add.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона!", http.StatusInternalServerError)
			return
		}

		categories, err := config.GetCategory(db)
		if err != nil {
			http.Error(w, "Не удалось загрузить данные!", http.StatusInternalServerError)
			return
		}

		data := AdditionPageData{
			Categories: categories,
		}

		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, "Ошибка отображения страницы!", http.StatusInternalServerError)
			return
		}

		return
	}

	// POST
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Получаем данные из формы
	description := strings.TrimSpace(r.FormValue("description"))
	amountStr := r.FormValue("amount")
	date := r.FormValue("date")
	categoryStr := r.FormValue("category_id")

	// Получаем категории для повторного отображения формы
	categories, err := config.GetCategory(db)
	if err != nil {
		http.Error(w, "Не удалось загрузить категории", http.StatusInternalServerError)
		return
	}

	// Сохраняем введённые данные
	data := AdditionPageData{
		Categories:  categories,
		Description: description,
		Amount:      amountStr,
		Date:        date,
	}

	// Получаем выбранную категорию
	categoryID, categoryErr := strconv.Atoi(categoryStr)
	if categoryErr == nil {
		data.CategoryID = categoryID
	}

	// Повторно отображаем форму с ошибкой
	showError := func(message string) {
		data.Error = message

		tmpl, err := template.ParseFiles("./web/layout.html", "./web/add.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusBadRequest)

		if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
		}
	}

	// Проверяем описание
	if description == "" {
		showError("Введите название расхода")
		return
	}

	// Проверяем сумму
	amount, err := strconv.Atoi(amountStr)
	if err != nil || amount <= 0 {
		showError("Сумма должна быть положительным числом")
		return
	}

	// Проверяем дату
	if _, err := time.Parse("2006-01-02", date); err != nil {
		showError("Укажите корректную дату")
		return
	}

	// Проверяем категорию
	if categoryErr != nil || categoryID <= 0 {
		showError("Выберите категорию")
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
		showError("Выбранная категория не существует")
		return
	}

	// Добавляем расход
	err = config.AddExpense(db, userID, description, amount, date, categoryID)
	if err != nil {
		http.Error(w, "Не удалось добавить расход", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
