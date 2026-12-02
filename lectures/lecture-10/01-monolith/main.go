// Монолит: HTTP-сервер и хранилище сессий в одном процессе.
// Хендлеры знают о хранилище только через интерфейс — по этой границе
// дальше и будем резать.
//
//	go run ./01-monolith
//	curl -i -d login=ivanov localhost:8080/login
//	curl -b session_id=<id> localhost:8080/
package main

import (
	"fmt"
	"log"
	"net/http"
)

type SessionManager interface {
	Create(s Session) SessionID
	Check(id SessionID) (Session, bool)
	Delete(id SessionID) bool
}

func newMux(sm SessionManager) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "нужен логин: POST /login", http.StatusUnauthorized)
			return
		}
		s, ok := sm.Check(SessionID{ID: c.Value})
		if !ok {
			http.Error(w, "сессия не найдена", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "Привет, %s (%s)\n", s.Login, s.UserAgent)
	})

	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		id := sm.Create(Session{
			Login:     r.FormValue("login"),
			UserAgent: r.UserAgent(),
		})
		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: id.ID, HttpOnly: true})
		fmt.Fprintln(w, "session_id:", id.ID)
	})

	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session_id"); err == nil {
			sm.Delete(SessionID{ID: c.Value})
		}
		http.SetCookie(w, &http.Cookie{Name: "session_id", MaxAge: -1})
	})

	return mux
}

func main() {
	log.Println("монолит слушает :8080")
	log.Fatal(http.ListenAndServe(":8080", newMux(NewManager())))
}
