package pkg

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Categoria struct {
	ID        uint    `gorm:"primaryKey;column:id" json:"id"`
	Nome      string  `gorm:"size:80;unique;not null;column:nome" json:"nome" validate:"required,min=2,max=80"`
	Descricao *string `gorm:"column:descricao" json:"descricao" validate:"omitempty"`
}

func (Categoria) TableName() string {
	return "categoria"
}

func RegisterCategoriaRoutes(r chi.Router) {
	r.Route("/categorias", func(r chi.Router) {
		r.Get("/", listCategorias)
		r.Get("/{id}", getCategoria)
		r.Post("/", createCategoria)
		r.Put("/{id}", updateCategoria)
		r.Delete("/{id}", deleteCategoria)
	})
}

func listCategorias(w http.ResponseWriter, r *http.Request) {
	var categorias []Categoria
	if err := db.Find(&categorias).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categorias)
}

func getCategoria(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var categoria Categoria
	if err := db.First(&categoria, id).Error; err != nil {
		http.Error(w, "Categoria não encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categoria)
}

func createCategoria(w http.ResponseWriter, r *http.Request) {
	var categoria Categoria
	if err := json.NewDecoder(r.Body).Decode(&categoria); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate struct
	if err := validate.Struct(&categoria); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Create(&categoria).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(categoria)
}

func updateCategoria(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var categoria Categoria
	if err := db.First(&categoria, id).Error; err != nil {
		http.Error(w, "Categoria não encontrada", http.StatusNotFound)
		return
	}

	var input Categoria
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	categoria.Nome = input.Nome
	categoria.Descricao = input.Descricao

	// Validate updated struct
	if err := validate.Struct(&categoria); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Save(&categoria).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categoria)
}

func deleteCategoria(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var categoria Categoria
	if err := db.First(&categoria, id).Error; err != nil {
		http.Error(w, "Categoria não encontrada", http.StatusNotFound)
		return
	}

	if err := db.Delete(&categoria).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
