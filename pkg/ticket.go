package pkg

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type Ticket struct {
	ID            uint         `gorm:"primaryKey;column:id" json:"id"`
	Titulo        string       `gorm:"size:200;not null;column:titulo" json:"titulo" validate:"required,min=3,max=200"`
	Descricao     string       `gorm:"not null;column:descricao" json:"descricao" validate:"required,min=5"`
	Status        string       `gorm:"type:status_ticket;default:aberto;not null;column:status" json:"status" validate:"required,oneof=aberto em_atendimento aguardando_cliente resolvido fechado cancelado"`
	Prioridade    string       `gorm:"type:prioridade_ticket;default:media;not null;column:prioridade" json:"prioridade" validate:"required,oneof=baixa media alta critica"`
	UsuarioID     uint         `gorm:"not null;column:usuario_id" json:"usuario_id" validate:"required,gt=0"`
	Usuario       *Usuario     `gorm:"foreignKey:UsuarioID" json:"usuario,omitempty"`
	ResponsavelID *uint        `gorm:"column:responsavel_id" json:"responsavel_id" validate:"omitempty,gt=0"`
	Responsavel   *Responsavel `gorm:"foreignKey:ResponsavelID" json:"responsavel,omitempty"`
	CategoriaID   *uint        `gorm:"column:categoria_id" json:"categoria_id" validate:"omitempty,gt=0"`
	Categoria     *Categoria   `gorm:"foreignKey:CategoriaID" json:"categoria,omitempty"`
	CriadoEm      time.Time    `gorm:"default:now();not null;column:criado_em" json:"criado_em"`
	AtualizadoEm  time.Time    `gorm:"default:now();not null;column:atualizado_em" json:"atualizado_em"`
	FechadoEm     *time.Time   `gorm:"column:fechado_em" json:"fechado_em"`
}

func (Ticket) TableName() string {
	return "ticket"
}

func RegisterTicketRoutes(r chi.Router) {
	r.Route("/tickets", func(r chi.Router) {
		r.Get("/", listTickets)
		r.Get("/{id}", getTicket)
		r.Post("/", createTicket)
		r.Put("/{id}", updateTicket)
		r.Delete("/{id}", deleteTicket)
	})
}

func listTickets(w http.ResponseWriter, r *http.Request) {
	var tickets []Ticket
	if err := db.Preload("Usuario").Preload("Responsavel").Preload("Responsavel.Usuario").Preload("Categoria").Find(&tickets).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tickets)
}

func getTicket(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var ticket Ticket
	if err := db.Preload("Usuario").Preload("Responsavel").Preload("Responsavel.Usuario").Preload("Categoria").First(&ticket, id).Error; err != nil {
		http.Error(w, "Ticket não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ticket)
}

func createTicket(w http.ResponseWriter, r *http.Request) {
	var ticket Ticket
	if err := json.NewDecoder(r.Body).Decode(&ticket); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if ticket.Status == "" {
		ticket.Status = "aberto"
	}
	if ticket.Prioridade == "" {
		ticket.Prioridade = "media"
	}
	now := time.Now()
	if ticket.CriadoEm.IsZero() {
		ticket.CriadoEm = now
	}
	if ticket.AtualizadoEm.IsZero() {
		ticket.AtualizadoEm = now
	}

	// Validate struct
	if err := validate.Struct(&ticket); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Create(&ticket).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Usuario").Preload("Responsavel").Preload("Responsavel.Usuario").Preload("Categoria").First(&ticket, ticket.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ticket)
}

func updateTicket(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var ticket Ticket
	if err := db.First(&ticket, id).Error; err != nil {
		http.Error(w, "Ticket não encontrado", http.StatusNotFound)
		return
	}

	var input Ticket
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ticket.Titulo = input.Titulo
	ticket.Descricao = input.Descricao
	ticket.Status = input.Status
	ticket.Prioridade = input.Prioridade
	ticket.UsuarioID = input.UsuarioID
	ticket.ResponsavelID = input.ResponsavelID
	ticket.CategoriaID = input.CategoriaID
	ticket.AtualizadoEm = time.Now()
	ticket.FechadoEm = input.FechadoEm

	// Validate updated struct
	if err := validate.Struct(&ticket); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.Save(&ticket).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db.Preload("Usuario").Preload("Responsavel").Preload("Responsavel.Usuario").Preload("Categoria").First(&ticket, ticket.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ticket)
}

func deleteTicket(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var ticket Ticket
	if err := db.First(&ticket, id).Error; err != nil {
		http.Error(w, "Ticket não encontrado", http.StatusNotFound)
		return
	}

	if err := db.Delete(&ticket).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
