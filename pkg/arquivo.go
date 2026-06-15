package pkg

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type Arquivo struct {
	ID           uint        `gorm:"primaryKey;column:id" json:"id"`
	NomeOriginal string      `gorm:"size:255;not null;column:nome_original" json:"nome_original" validate:"required,max=255"`
	Uri          string      `gorm:"size:500;not null;column:uri" json:"uri" validate:"required,max=500"`
	TipoMime     *string     `gorm:"size:100;column:tipo_mime" json:"tipo_mime" validate:"omitempty,max=100"`
	TamanhoBytes *int        `gorm:"column:tamanho_bytes" json:"tamanho_bytes" validate:"omitempty,gt=0"`
	ComentarioID *uint       `gorm:"column:comentario_id" json:"comentario_id" validate:"omitempty,gt=0"`
	Comentario   *Comentario `gorm:"foreignKey:ComentarioID" json:"comentario,omitempty"`
	TicketID     *uint       `gorm:"column:ticket_id" json:"ticket_id" validate:"omitempty,gt=0"`
	Ticket       *Ticket     `gorm:"foreignKey:TicketID" json:"ticket,omitempty"`
	CriadoEm     time.Time   `gorm:"default:now();not null;column:criado_em" json:"criado_em"`
}

func (Arquivo) TableName() string {
	return "arquivo"
}

func RegisterArquivoRoutes(r chi.Router) {
	r.Route("/arquivos", func(r chi.Router) {
		r.Get("/", listArquivos)
		r.Get("/{id}", getArquivo)
		r.Post("/", createArquivo)
		r.Put("/{id}", updateArquivo)
		r.Delete("/{id}", deleteArquivo)
	})
}

func listArquivos(w http.ResponseWriter, r *http.Request) {
	var arquivos []Arquivo
	if err := db.Preload("Comentario").Preload("Ticket").Find(&arquivos).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(arquivos)
}

func getArquivo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var arquivo Arquivo
	if err := db.Preload("Comentario").Preload("Ticket").First(&arquivo, id).Error; err != nil {
		http.Error(w, "Arquivo não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(arquivo)
}

func createArquivo(w http.ResponseWriter, r *http.Request) {
	var arquivo Arquivo
	if err := json.NewDecoder(r.Body).Decode(&arquivo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if arquivo.CriadoEm.IsZero() {
		arquivo.CriadoEm = time.Now()
	}

	// Validate struct
	if err := validate.Struct(&arquivo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate check constraint: comentario_id IS NOT NULL OR ticket_id IS NOT NULL
	if arquivo.ComentarioID == nil && arquivo.TicketID == nil {
		http.Error(w, "O arquivo deve estar associado a um comentário ou a um ticket", http.StatusBadRequest)
		return
	}

	if err := db.Create(&arquivo).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Comentario").Preload("Ticket").First(&arquivo, arquivo.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(arquivo)
}

func updateArquivo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var arquivo Arquivo
	if err := db.First(&arquivo, id).Error; err != nil {
		http.Error(w, "Arquivo não encontrado", http.StatusNotFound)
		return
	}

	var input Arquivo
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	arquivo.NomeOriginal = input.NomeOriginal
	arquivo.Uri = input.Uri
	arquivo.TipoMime = input.TipoMime
	arquivo.TamanhoBytes = input.TamanhoBytes
	arquivo.ComentarioID = input.ComentarioID
	arquivo.TicketID = input.TicketID

	// Validate updated struct
	if err := validate.Struct(&arquivo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate check constraint: comentario_id IS NOT NULL OR ticket_id IS NOT NULL
	if arquivo.ComentarioID == nil && arquivo.TicketID == nil {
		http.Error(w, "O arquivo deve estar associado a um comentário ou a um ticket", http.StatusBadRequest)
		return
	}

	if err := db.Save(&arquivo).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Comentario").Preload("Ticket").First(&arquivo, arquivo.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(arquivo)
}

func deleteArquivo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var arquivo Arquivo
	if err := db.First(&arquivo, id).Error; err != nil {
		http.Error(w, "Arquivo não encontrado", http.StatusNotFound)
		return
	}

	if err := db.Delete(&arquivo).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
