package middleware

import (
	"html/template"
	"log"
	"net/http"
	"runtime/debug"
)

// Middleware для перехвата паники
func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v\n%s", err, debug.Stack())

				tmpl, templateErr := template.ParseFiles(
					"./web/layout.html",
					"./web/500.html",
				)

				if templateErr != nil {
					http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
					return
				}

				w.WriteHeader(http.StatusInternalServerError)

				if err := tmpl.ExecuteTemplate(w, "layout", nil); err != nil {
					log.Printf("Ошибка отображения страницы 500: %v", err)
				}
			}
		}()

		next.ServeHTTP(w, r)
	})
}
