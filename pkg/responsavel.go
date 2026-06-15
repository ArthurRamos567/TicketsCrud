package pkg

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Responsavel struct {
	ID            uint      `gorm:"primaryKey;column:id" json:"id"`
	Cargo         string    `gorm:"size:80;not null;column:cargo" json:"cargo" validate:"required,min=2,max=80"`
	Especialidade *string   `gorm:"size:120;column:especialidade" json:"especialidade" validate:"omitempty,max=120"`
	UsuarioID     uint      `gorm:"unique;not null;column:usuario_id" json:"usuario_id" validate:"required,gt=0"`
	Usuario       *Usuario  `gorm:"foreignKey:UsuarioID" json:"usuario,omitempty"`
}

func (Responsavel) TableName() string {
	return "responsavel"
}

func RegisterResponsavelRoutes(r chi.Router) {
	r.Route("/responsaveis", func(r chi.Router) {
		r.Get("/", listResponsaveis)
		r.Get("/{id}", getResponsavel)
		r.Post("/", createResponsavel)
		r.Put("/{id}", updateResponsavel)
		r.Delete("/{id}", deleteResponsavel)
	})
}

func listResponsaveis(w http.ResponseWriter, r *http.Request) {
	var responsaveis []Responsavel
	if err := db.Preload("Usuario").Find(&responsaveis).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responsaveis)
}

func getResponsavel(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var responsavel Responsavel
	if err := db.Preload("Usuario").First(&responsavel, id).Error; err != nil {
		http.Error(w, "Responsável não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responsavel)
}

func createResponsavel(w http.ResponseWriter, r *http.Request) {
	var responsavel Responsavel
	if err := json.NewDecoder(r.Body).Decode(&responsavel); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate struct
	if err := validate.Struct(&responsavel); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Create(&responsavel).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Load relation after creation
	db.Preload("Usuario").First(&responsavel, responsavel.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responsavel)
}

func updateResponsavel(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var responsavel Responsavel
	if err := db.First(&responsavel, id).Error; err != nil {
		http.Error(w, "Responsável não encontrado", http.StatusNotFound)
		return
	}

	var input Responsavel
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	responsavel.Cargo = input.Cargo
	responsavel.Especialidade = input.Especialidade
	responsavel.UsuarioID = input.UsuarioID

	// Validate updated struct
	if err := validate.Struct(&responsavel); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Save(&responsavel).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Usuario").First(&responsavel, responsavel.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responsavel)
}

func deleteResponsavel(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var responsavel Responsavel
	if err := db.First(&responsavel, id).Error; err != nil {
		http.Error(w, "Responsável não encontrado", http.StatusNotFound)
		return
	}

	if err := db.Delete(&responsavel).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
