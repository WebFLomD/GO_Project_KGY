package main

import (
	"expenses/config"
	"expenses/controllers"
	"expenses/middleware"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"expenses/migrations"
	"html/template"

	"github.com/gorilla/sessions"
)


func main() {
	// Загружаем настройки из .env
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используются системные переменные")
	}

	// Подключение к базе данных
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}

	// Выполняем миграции
	if err := migrations.Run(db); err != nil {
		log.Fatal("Ошибка выполнения миграций:", err)
	}

	// Повторно подключаемся к базе после миграций
	db, err = config.ConnectDB()
	if err != nil {
		log.Fatal("Ошибка повторного подключения к базе данных:", err)
	}

	defer db.Close()

	log.Println("Миграции успешно проверены")

	// Получение секретного ключа
	// Получение секретного ключа из .env
	secret := os.Getenv("SESSION_KEY")

	if len(secret) < 32 {
		log.Fatal("Задайте SESSION_KEY длиной не менее 32 символов")
	}

	// Создание хранилища сессий
	store := sessions.NewCookieStore([]byte(secret))

	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	// Регистрация и авторизация
	http.HandleFunc("/registration", controllers.RegistrationHandler(db, store))
	http.HandleFunc("/login", controllers.LoginHandler(db, store))
	http.HandleFunc("/logout", controllers.LogoutHandler(store))

	// API статистики
	http.HandleFunc("/api/stats/by-category", controllers.CategoryStatsHandler(db, store))
	http.HandleFunc("/api/stats/by-month", controllers.MonthlyStatsHandler(db, store))

	// Открытая страница
	http.HandleFunc("/about", controllers.ActionAbout)
	
	// Страница статистики
	http.Handle("/stats", middleware.AuthRequired(store, http.HandlerFunc(controllers.StatsPageHandler)))

	// Главная страница
	http.Handle("/", middleware.AuthRequired(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			tmpl, err := template.ParseFiles(
				"./web/layout.html",
				"./web/404.html",
			)

			if err != nil {
				http.Error(w, "Страница не найдена", http.StatusNotFound)
				return
			}

			w.WriteHeader(http.StatusNotFound)
			tmpl.ExecuteTemplate(w, "layout", nil)
			return
		}

		controllers.ActionHome(db, store, w, r)
	})))

	// Добавление расхода
	http.Handle("/add", middleware.AuthRequired(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		controllers.ActionAddition(db, store, w, r)
	})))

	// Редактирование расхода
	http.Handle("/edit", middleware.AuthRequired(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		controllers.EditExpense(db, store, w, r)
	})))

	// Удаление расхода
	http.Handle("/delete", middleware.AuthRequired(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		controllers.DeleteExpense(db, store, w, r)
	})))

	// Экспорт расходов в CSV
	http.Handle("/export", middleware.AuthRequired(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		controllers.ExportExpenses(db, store, w, r)
	})))

	// Подключение статических файлов (CSS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))

	// Запуск сервера
	port := os.Getenv("SERVER_PORT")

	if port == "" {
		port = "8080"
	}

	log.Println("Сервер запущен: http://localhost:" + port)

	// Подключаем middleware логирования ко всем маршрутам
	handler := middleware.LoggingMiddleware(
		middleware.RecoverMiddleware(http.DefaultServeMux),
	)

	// Тестирование ошибки 500
	// http.HandleFunc("/test-panic", func(w http.ResponseWriter, r *http.Request) {
	// 	panic("Тестовая паника")
	// })

	// Запуск сервера
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
