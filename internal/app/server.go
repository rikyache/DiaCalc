package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"diacalc/internal/domain"
	"diacalc/internal/service"
)

type Server struct {
	service *service.Service
	static  http.Handler
}

func NewServer(service *service.Service, static http.Handler) *Server {
	return &Server{service: service, static: static}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/products", s.products)
	mux.HandleFunc("POST /api/products", s.saveProduct)
	mux.HandleFunc("DELETE /api/products", s.deleteProduct)
	mux.HandleFunc("POST /api/import/products", s.importProducts)
	mux.HandleFunc("GET /api/dishes", s.dishes)
	mux.HandleFunc("POST /api/dishes", s.saveDish)
	mux.HandleFunc("DELETE /api/dishes", s.deleteDish)
	mux.HandleFunc("GET /api/settings", s.settings)
	mux.HandleFunc("POST /api/settings", s.saveSettings)
	mux.HandleFunc("POST /api/calculate", s.calculate)
	mux.HandleFunc("POST /api/meals", s.saveMeal)
	mux.HandleFunc("GET /api/meals", s.meals)
	mux.HandleFunc("DELETE /api/meals", s.deleteMeal)
	mux.HandleFunc("GET /api/export", s.export)
	mux.Handle("/", s.static)
	return mux
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) products(w http.ResponseWriter, r *http.Request) {
	products, err := s.service.Products.List(r.URL.Query().Get("q"))
	writeResult(w, products, err)
}

func (s *Server) saveProduct(w http.ResponseWriter, r *http.Request) {
	var product domain.Product
	if err := readJSON(r, &product); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.service.SaveProduct(product)
	writeResult(w, saved, err)
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	writeResult(w, map[string]bool{"ok": true}, s.service.Products.Delete(r.URL.Query().Get("id")))
}

func (s *Server) importProducts(w http.ResponseWriter, r *http.Request) {
	var req service.ImportProductsRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	result, err := s.service.ImportProducts(req)
	writeResult(w, result, err)
}

func (s *Server) dishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := s.service.Dishes.List(r.URL.Query().Get("q"))
	writeResult(w, dishes, err)
}

func (s *Server) saveDish(w http.ResponseWriter, r *http.Request) {
	var dish domain.Dish
	if err := readJSON(r, &dish); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.service.SaveDish(dish)
	writeResult(w, saved, err)
}

func (s *Server) deleteDish(w http.ResponseWriter, r *http.Request) {
	writeResult(w, map[string]bool{"ok": true}, s.service.Dishes.Delete(r.URL.Query().Get("id")))
}

func (s *Server) settings(w http.ResponseWriter, _ *http.Request) {
	settings, err := s.service.Settings.Get()
	writeResult(w, settings, err)
}

func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) {
	var settings domain.Settings
	if err := readJSON(r, &settings); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.service.SaveSettings(settings)
	writeResult(w, saved, err)
}

func (s *Server) calculate(w http.ResponseWriter, r *http.Request) {
	var req service.CalculateMealRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	meal, err := s.service.CalculateMeal(req)
	writeResult(w, meal, err)
}

func (s *Server) saveMeal(w http.ResponseWriter, r *http.Request) {
	var req service.CalculateMealRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	meal, err := s.service.SaveMeal(req)
	writeResult(w, meal, err)
}

func (s *Server) meals(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	meals, err := s.service.Meals.List(limit)
	writeResult(w, meals, err)
}

func (s *Server) deleteMeal(w http.ResponseWriter, r *http.Request) {
	writeResult(w, map[string]bool{"ok": true}, s.service.Meals.Delete(r.URL.Query().Get("id")))
}

func (s *Server) export(w http.ResponseWriter, _ *http.Request) {
	settings, err := s.service.Settings.Get()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	products, err := s.service.Products.List("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	dishes, err := s.service.Dishes.List("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	meals, err := s.service.Meals.List(200)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"settings": settings,
		"products": products,
		"dishes":   dishes,
		"meals":    meals,
	})
}

func readJSON(r *http.Request, target any) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(target)
}

func writeResult(w http.ResponseWriter, value any, err error) {
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
