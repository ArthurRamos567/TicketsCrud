package pkg

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type Comentario struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	Conteudo  string    `gorm:"not null;column:conteudo" json:"conteudo" validate:"required,min=1"`
	Interno   bool      `gorm:"default:false;not null;column:interno" json:"interno"`
	UsuarioID uint      `gorm:"not null;column:usuario_id" json:"usuario_id" validate:"required,gt=0"`
	Usuario   *Usuario  `gorm:"foreignKey:UsuarioID" json:"usuario,omitempty"`
	TicketID  uint      `gorm:"not null;column:ticket_id" json:"ticket_id" validate:"required,gt=0"`
	Ticket    *Ticket   `gorm:"foreignKey:TicketID" json:"ticket,omitempty"`
	CriadoEm  time.Time `gorm:"default:now();not null;column:criado_em" json:"criado_em"`
}

func (Comentario) TableName() string {
	return "comentario"
}

func RegisterComentarioRoutes(r chi.Router) {
	r.Route("/comentarios", func(r chi.Router) {
		r.Get("/", listComentarios)
		r.Get("/{id}", getComentario)
		r.Post("/", createComentario)
		r.Put("/{id}", updateComentario)
		r.Delete("/{id}", deleteComentario)
	})
}

func listComentarios(w http.ResponseWriter, r *http.Request) {
	var comentarios []Comentario
	if err := db.Preload("Usuario").Preload("Ticket").Find(&comentarios).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comentarios)
}

func getComentario(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var comentario Comentario
	if err := db.Preload("Usuario").Preload("Ticket").First(&comentario, id).Error; err != nil {
		http.Error(w, "Comentário não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comentario)
}

func createComentario(w http.ResponseWriter, r *http.Request) {
	var comentario Comentario
	if err := json.NewDecoder(r.Body).Decode(&comentario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if comentario.CriadoEm.IsZero() {
		comentario.CriadoEm = time.Now()
	}

	// Validate struct
	if err := validate.Struct(&comentario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Create(&comentario).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Usuario").Preload("Ticket").First(&comentario, comentario.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(comentario)
}

func updateComentario(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var comentario Comentario
	if err := db.First(&comentario, id).Error; err != nil {
		http.Error(w, "Comentário não encontrado", http.StatusNotFound)
		return
	}

	var input Comentario
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	comentario.Conteudo = input.Conteudo
	comentario.Interno = input.Interno
	comentario.UsuarioID = input.UsuarioID
	comentario.TicketID = input.TicketID

	// Validate updated struct
	if err := validate.Struct(&comentario); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Save(&comentario).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Usuario").Preload("Ticket").First(&comentario, comentario.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comentario)
}

func deleteComentario(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var comentario Comentario
	if err := db.First(&comentario, id).Error; err != nil {
		http.Error(w, "Comentário não encontrado", http.StatusNotFound)
		return
	}

	if err := db.Delete(&comentario).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
