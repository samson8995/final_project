package api

import "net/http"

var authPassword string

func Init(password string) {
	authPassword = password

	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/signin", method(http.MethodPost, signinHandler))
	http.HandleFunc("/api/task", auth(taskHandler))
	http.HandleFunc("/api/task/done", auth(method(http.MethodPost, doneTaskHandler)))
	http.HandleFunc("/api/tasks", auth(method(http.MethodGet, tasksHandler)))
}

func method(allowed string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != allowed {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается"})
			return
		}

		next(w, r)
	}
}
