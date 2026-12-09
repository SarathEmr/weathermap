package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"weathermap/controller"
	"weathermap/handler"
	"weathermap/repository"
)

type server struct {
	db     *dbPool
	config Config
}

func main() {
	config, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("-- config.CORSAllowedOrigin = ", config.CORSAllowedOrigin)

	db, err := newDBPool(context.Background(), config)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Load().Close()

	s := &server{db: db, config: config}
	weatherDataRepo := repository.NewWeatherDataRepository(db)
	weatherDataController := controller.NewWeatherDataController(weatherDataRepo)
	weatherDataHandler := handler.NewWeatherDataHandler(weatherDataController, config.CORSAllowedOrigin)
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.root)
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/weatherdata", weatherDataHandler.GetWeatherData)
	mux.HandleFunc("/weatherdata/recent", weatherDataHandler.GetWeatherData)

	log.Println("app listening on :3000")
	if err := http.ListenAndServe(":"+config.Port, mux); err != nil {
		log.Fatal(err)
	}
}

func (s *server) root(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// s.fetchData()
	writeJSON(w, http.StatusOK, map[string]string{"service": "weathermap", "status": "ok"})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.db.Load().PingContext(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unhealthy"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
