package server

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/jpalardy/memora/deck"
)

type Server struct {
	AssetsHandler http.Handler
	Filenames     []string
	Styles        []string
	LogAll        bool
}

func LoggingMiddleware(logAll bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if logAll || w.Header().Get("X-Skip-Log") == "" {
			log.Printf("%s %s %dms", r.Method, r.URL.Path, time.Since(start).Milliseconds())
		}
	})
}

func (s *Server) NewHandler() http.Handler {
	mux := http.NewServeMux()

	// static files
	mux.Handle("GET /", overlay(s.AssetsHandler, http.FileServer(http.Dir("."))))

	// add routes
	mux.HandleFunc("GET /css/app.css", s.getStyles)
	mux.HandleFunc("GET /decks.json", s.getDecks)
	mux.HandleFunc("POST /decks", s.postDecks)

	return LoggingMiddleware(s.LogAll, mux)
}

func readDecks(filenames []string) ([]deck.ClientDeck, error) {
	today := time.Now().Format("2006-01-02")
	decks := make([]deck.ClientDeck, 0, len(filenames))

	for _, filename := range filenames {
		d, err := deck.Read(filename)
		if err != nil {
			return nil, err
		}
		decks = append(decks, d.Filter(today).ToClient())
	}

	return decks, nil
}

//-------------------------------------------------

func (s Server) getDecks(w http.ResponseWriter, r *http.Request) {
	decks, err := readDecks(s.Filenames)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(decks)
}

func (s Server) postDecks(w http.ResponseWriter, r *http.Request) {
	var updates []deck.Update

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&updates); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := deck.UpdateFromClient(updates); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	decks, err := readDecks(s.Filenames)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(decks)
}

func (s Server) getStyles(w http.ResponseWriter, r *http.Request) {
	t, err := template.New("greeting").Parse(`
@import "/css/base.css";
{{- range .Styles}}
@import "/{{.}}"
{{- end}}
`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("X-Skip-Log", "1")
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	if err := t.Execute(w, struct{ Styles []string }{Styles: s.Styles}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
