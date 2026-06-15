package pkg

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type Usuario struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	Nome      string    `gorm:"size:120;not null;column:nome" json:"nome" validate:"required,min=2,max=120"`
	Email     string    `gorm:"size:150;unique;not null;column:email" json:"email" validate:"required,email,max=150"`
	Telefone  *string   `gorm:"size:20;column:telefone" json:"telefone" validate:"omitempty,max=20"`
	SenhaHash string    `gorm:"size:255;not null;column:senha_hash" json:"senha_hash" validate:"required,min=6,max=255"`
	Role      string    `gorm:"type:role_usuario;default:cliente;not null;column:role" json:"role" validate:"required,oneof=cliente tecnico admin"`
	Ativo     bool      `gorm:"default:true;not null;column:ativo" json:"ativo"`
	CriadoEm  time.Time `gorm:"default:now();not null;column:criado_em" json:"criado_em"`
}

func (Usuario) TableName() string {
	return "usuario"
}

func RegisterUsuarioRoutes(r chi.Router) {
	r.Route("/usuarios", func(r chi.Router) {
		r.Get("/", listUsuarios)
		r.Get("/{id}", getUsuario)
		r.Post("/", createUsuario)
		r.Put("/{id}", updateUsuario)
		r.Delete("/{id}", deleteUsuario)
	})
}

func listUsuarios(w http.ResponseWriter, r *http.Request) {
	var usuarios []Usuario
	if err := db.Find(&usuarios).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(usuarios)
}

func getUsuario(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var usuario Usuario
	if err := db.First(&usuario, id).Error; err != nil {
		http.Error(w, "Usuário não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(usuario)
}

func createUsuario(w http.ResponseWriter, r *http.Request) {
	var usuario Usuario
	if err := json.NewDecoder(r.Body).Decode(&usuario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Default values matching database defaults
	if usuario.Role == "" {
		usuario.Role = "cliente"
	}
	if usuario.CriadoEm.IsZero() {
		usuario.CriadoEm = time.Now()
	}

	// Validate struct with raw password
	if err := validate.Struct(&usuario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Hash password
	hashed, err := HashPassword(usuario.SenhaHash)
	if err != nil {
		http.Error(w, "Erro ao processar senha", http.StatusInternalServerError)
		return
	}
	usuario.SenhaHash = hashed

	if err := db.Create(&usuario).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(usuario)
}

func updateUsuario(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var usuario Usuario
	if err := db.First(&usuario, id).Error; err != nil {
		http.Error(w, "Usuário não encontrado", http.StatusNotFound)
		return
	}

	var input Usuario
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Update fields
	usuario.Nome = input.Nome
	usuario.Email = input.Email
	usuario.Telefone = input.Telefone
	if input.SenhaHash != "" {
		if len(input.SenhaHash) < 6 || len(input.SenhaHash) > 255 {
			http.Error(w, "senha_hash: deve ter no mínimo 6 caracteres", http.StatusBadRequest)
			return
		}
		hashed, err := HashPassword(input.SenhaHash)
		if err != nil {
			http.Error(w, "Erro ao criptografar senha", http.StatusInternalServerError)
			return
		}
		usuario.SenhaHash = hashed
	}
	if input.Role != "" {
		usuario.Role = input.Role
	}
	usuario.Ativo = input.Ativo

	// Validate updated struct
	if err := validate.Struct(&usuario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Save(&usuario).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(usuario)
}

func deleteUsuario(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var usuario Usuario
	if err := db.First(&usuario, id).Error; err != nil {
		http.Error(w, "Usuário não encontrado", http.StatusNotFound)
		return
	}

	if err := db.Delete(&usuario).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
