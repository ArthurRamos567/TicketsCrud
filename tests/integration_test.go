package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"tickets-crud/pkg"
)

var testRouter *chi.Mux
var adminToken string
var clientToken string

func TestMain(m *testing.M) {
	// 1. Setup the database
	db, err := setupTestDB()
	if err != nil {
		fmt.Printf("Error setting up test DB: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize the router
	testRouter = chi.NewRouter()
	testRouter.Use(middleware.Logger)
	testRouter.Use(middleware.Recoverer)

	// Public routes
	testRouter.Post("/login", pkg.Login)
	testRouter.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	// Protected routes
	testRouter.Group(func(r chi.Router) {
		r.Use(pkg.AuthMiddleware)

		pkg.RegisterUsuarioRoutes(r)
		pkg.RegisterCategoriaRoutes(r)
		pkg.RegisterResponsavelRoutes(r)
		pkg.RegisterTicketRoutes(r)
		pkg.RegisterComentarioRoutes(r)
		pkg.RegisterArquivoRoutes(r)
	})

	// 3. Obtain authentication tokens
	adminToken = fetchToken("fernanda.rocha@email.com", "hash_fernanda")
	clientToken = fetchToken("ana.lima@email.com", "hash_ana")

	// 4. Run the tests
	code := m.Run()

	// 5. Cleanup
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.Close()
	}

	os.Exit(code)
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

func setupTestDB() (*gorm.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	pass := getEnv("DB_PASSWORD", "postgres")
	name := getEnv("TEST_DB_NAME", getEnv("DB_NAME", "assistencia_tecnica"))
	ssl := getEnv("DB_SSLMODE", "disable")

	// 1. Ensure database exists
	dsnRoot := fmt.Sprintf("host=%s user=%s password=%s dbname=postgres port=%s sslmode=%s", host, user, pass, port, ssl)
	dbRoot, err := gorm.Open(postgres.Open(dsnRoot), &gorm.Config{})
	if err == nil {
		dbRoot.Exec(fmt.Sprintf("CREATE DATABASE %s", name))
		if sqlDB, err := dbRoot.DB(); err == nil {
			sqlDB.Close()
		}
	}

	// 2. Connect via pkg.Init (which configures package variables)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", host, user, pass, name, port, ssl)
	if err := pkg.Init(dsn); err != nil {
		return nil, fmt.Errorf("failed to init pkg: %w", err)
	}

	gdb := pkg.GetDB()

	// 3. Drop all tables cascade to clean database
	tables := []string{"avaliacao", "arquivo", "historico_status", "comentario", "ticket", "responsavel", "categoria", "usuario"}
	for _, table := range tables {
		gdb.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", table))
	}
	gdb.Exec("DROP TYPE IF EXISTS status_ticket CASCADE")
	gdb.Exec("DROP TYPE IF EXISTS prioridade_ticket CASCADE")
	gdb.Exec("DROP TYPE IF EXISTS role_usuario CASCADE")

	// 4. Read and run script 1 (tables and inserts)
	script1, err := os.ReadFile("../create e insert - assistencia técnica.sql")
	if err != nil {
		return nil, fmt.Errorf("failed to read create script: %w", err)
	}
	if err := gdb.Exec(string(script1)).Error; err != nil {
		return nil, fmt.Errorf("failed to execute create script: %w", err)
	}

	// 5. Read and run script 2 (views, functions, triggers)
	script2, err := os.ReadFile("../views functions procedures triggers - assistencia técnica.sql")
	if err != nil {
		return nil, fmt.Errorf("failed to read views script: %w", err)
	}
	if err := gdb.Exec(string(script2)).Error; err != nil {
		return nil, fmt.Errorf("failed to execute views script: %w", err)
	}

	return gdb, nil
}

func fetchToken(email, password string) string {
	payload := map[string]string{
		"email": email,
		"senha": password,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		panic(fmt.Sprintf("failed to login: status %d, body: %s", w.Code, w.Body.String()))
	}

	var res pkg.LoginResponse
	json.NewDecoder(w.Body).Decode(&res)
	return res.Token
}

func performRequest(method, url string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBytes)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, url, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func TestPing(t *testing.T) {
	w := performRequest("GET", "/ping", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", w.Code)
	}
	if w.Body.String() != "pong" {
		t.Errorf("Expected 'pong', got %q", w.Body.String())
	}
}

func TestLogin(t *testing.T) {
	t.Run("Valid Login", func(t *testing.T) {
		w := performRequest("POST", "/login", map[string]string{
			"email": "ana.lima@email.com",
			"senha": "hash_ana",
		}, "")
		if w.Code != http.StatusOK {
			t.Errorf("Expected 200 OK, got %d", w.Code)
		}
		var res pkg.LoginResponse
		if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
			t.Fatal(err)
		}
		if res.Token == "" {
			t.Error("Expected token, got empty string")
		}
		if res.Usuario.Email != "ana.lima@email.com" {
			t.Errorf("Expected email ana.lima@email.com, got %s", res.Usuario.Email)
		}
	})

	t.Run("Invalid Password", func(t *testing.T) {
		w := performRequest("POST", "/login", map[string]string{
			"email": "ana.lima@email.com",
			"senha": "wrongpassword",
		}, "")
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401 Unauthorized, got %d", w.Code)
		}
	})
}

func TestAuthMiddleware(t *testing.T) {
	t.Run("Missing Authorization Header", func(t *testing.T) {
		w := performRequest("GET", "/usuarios", nil, "")
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401, got %d", w.Code)
		}
	})

	t.Run("Invalid Token Format", func(t *testing.T) {
		w := performRequest("GET", "/usuarios", nil, "invalidtoken")
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401, got %d", w.Code)
		}
	})
}

func TestUsuariosCRUD(t *testing.T) {
	// 1. List Users
	w := performRequest("GET", "/usuarios", nil, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var users []pkg.Usuario
	json.NewDecoder(w.Body).Decode(&users)
	if len(users) < 6 {
		t.Errorf("Expected at least 6 seed users, got %d", len(users))
	}

	// 2. Create User
	newUserPayload := map[string]interface{}{
		"nome":       "Novo Testador",
		"email":      "testador.novo@email.com",
		"senha_hash": "senhaSegura123",
		"role":       "tecnico",
	}
	w = performRequest("POST", "/usuarios", newUserPayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}
	var createdUser pkg.Usuario
	json.NewDecoder(w.Body).Decode(&createdUser)
	if createdUser.ID == 0 || createdUser.Nome != "Novo Testador" {
		t.Errorf("Created user fields are incorrect: %+v", createdUser)
	}

	// 3. Get Created User
	w = performRequest("GET", fmt.Sprintf("/usuarios/%d", createdUser.ID), nil, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
	var fetchedUser pkg.Usuario
	json.NewDecoder(w.Body).Decode(&fetchedUser)
	if fetchedUser.Email != "testador.novo@email.com" {
		t.Errorf("Fetched user email mismatch: %s", fetchedUser.Email)
	}

	// 4. Update User
	updatePayload := map[string]interface{}{
		"nome":       "Testador Editado",
		"email":      "testador.editado@email.com",
		"senha_hash": "novaSenha321",
		"role":       "tecnico",
	}
	w = performRequest("PUT", fmt.Sprintf("/usuarios/%d", createdUser.ID), updatePayload, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var updatedUser pkg.Usuario
	json.NewDecoder(w.Body).Decode(&updatedUser)
	if updatedUser.Nome != "Testador Editado" || updatedUser.Email != "testador.editado@email.com" {
		t.Errorf("Updated user fields mismatch: %+v", updatedUser)
	}

	// 5. Delete User
	w = performRequest("DELETE", fmt.Sprintf("/usuarios/%d", createdUser.ID), nil, adminToken)
	if w.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", w.Code)
	}

	// 6. Get Deleted User (should be 404)
	w = performRequest("GET", fmt.Sprintf("/usuarios/%d", createdUser.ID), nil, adminToken)
	if w.Code != http.StatusNotFound {
		t.Errorf("Expected 404 for deleted user, got %d", w.Code)
	}
}

func TestCategoriasCRUD(t *testing.T) {
	// 1. List
	w := performRequest("GET", "/categorias", nil, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", w.Code)
	}
	var categories []pkg.Categoria
	json.NewDecoder(w.Body).Decode(&categories)
	if len(categories) < 6 {
		t.Errorf("Expected at least 6 categories, got %d", len(categories))
	}

	// 2. Create
	newCatPayload := map[string]interface{}{
		"nome":      "Nova Categoria Integracao",
		"descricao": "Descricao de teste",
	}
	w = performRequest("POST", "/categorias", newCatPayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdCat pkg.Categoria
	json.NewDecoder(w.Body).Decode(&createdCat)
	if createdCat.ID == 0 || createdCat.Nome != "Nova Categoria Integracao" {
		t.Errorf("Created category mismatch: %+v", createdCat)
	}

	// 3. Get
	w = performRequest("GET", fmt.Sprintf("/categorias/%d", createdCat.ID), nil, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 4. Update
	updateCatPayload := map[string]interface{}{
		"nome":      "Categoria Integracao Editada",
		"descricao": "Descricao editada",
	}
	w = performRequest("PUT", fmt.Sprintf("/categorias/%d", createdCat.ID), updateCatPayload, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 5. Delete
	w = performRequest("DELETE", fmt.Sprintf("/categorias/%d", createdCat.ID), nil, adminToken)
	if w.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", w.Code)
	}
}

func TestResponsaveisCRUD(t *testing.T) {
	// 1. Create a user with role 'tecnico' first
	tecnicoPayload := map[string]interface{}{
		"nome":       "Tecnico de Testes",
		"email":      "tecnico.testes@email.com",
		"senha_hash": "senhaSegura123",
		"role":       "tecnico",
	}
	w := performRequest("POST", "/usuarios", tecnicoPayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to create tecnico user: %d, %s", w.Code, w.Body.String())
	}
	var tecnicoUser pkg.Usuario
	json.NewDecoder(w.Body).Decode(&tecnicoUser)

	// 2. List Responsaveis
	w = performRequest("GET", "/responsaveis", nil, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", w.Code)
	}
	var list []pkg.Responsavel
	json.NewDecoder(w.Body).Decode(&list)
	if len(list) < 3 {
		t.Errorf("Expected at least 3 seed responsaveis, got %d", len(list))
	}

	// 3. Create Responsavel
	newRespPayload := map[string]interface{}{
		"cargo":         "Técnico de Integração N3",
		"especialidade": "Testes unitários e de integração",
		"usuario_id":    tecnicoUser.ID,
	}
	w = performRequest("POST", "/responsaveis", newRespPayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdResp pkg.Responsavel
	json.NewDecoder(w.Body).Decode(&createdResp)
	if createdResp.ID == 0 || createdResp.Cargo != "Técnico de Integração N3" {
		t.Errorf("Created responsavel mismatch: %+v", createdResp)
	}

	// 4. Get
	w = performRequest("GET", fmt.Sprintf("/responsaveis/%d", createdResp.ID), nil, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 5. Update
	updatePayload := map[string]interface{}{
		"cargo":         "Técnico Especialista",
		"especialidade": "Kubernetes",
		"usuario_id":    tecnicoUser.ID,
	}
	w = performRequest("PUT", fmt.Sprintf("/responsaveis/%d", createdResp.ID), updatePayload, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 6. Delete
	w = performRequest("DELETE", fmt.Sprintf("/responsaveis/%d", createdResp.ID), nil, adminToken)
	if w.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", w.Code)
	}

	// Clean up user
	wCleanup := performRequest("DELETE", fmt.Sprintf("/usuarios/%d", tecnicoUser.ID), nil, adminToken)
	if wCleanup.Code != http.StatusNoContent {
		t.Errorf("Expected 204 for user cleanup, got %d", wCleanup.Code)
	}
}

func TestTicketsCRUD(t *testing.T) {
	// 1. List Tickets
	w := performRequest("GET", "/tickets", nil, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", w.Code)
	}
	var tickets []pkg.Ticket
	json.NewDecoder(w.Body).Decode(&tickets)
	if len(tickets) < 6 {
		t.Errorf("Expected at least 6 seed tickets, got %d", len(tickets))
	}

	// 2. Create Ticket (using user 1, category 1, responsavel 1)
	newTicketPayload := map[string]interface{}{
		"titulo":         "Erro de Integracao no Servico",
		"descricao":      "Detalhes sobre o problema encontrado durante os testes",
		"status":         "aberto",
		"prioridade":     "media",
		"usuario_id":     1,
		"categoria_id":   1,
		"responsavel_id": 1,
	}
	w = performRequest("POST", "/tickets", newTicketPayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdTicket pkg.Ticket
	json.NewDecoder(w.Body).Decode(&createdTicket)
	if createdTicket.ID == 0 || createdTicket.Titulo != "Erro de Integracao no Servico" {
		t.Errorf("Created ticket mismatch: %+v", createdTicket)
	}

	// 3. Get
	w = performRequest("GET", fmt.Sprintf("/tickets/%d", createdTicket.ID), nil, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 4. Update
	updatePayload := map[string]interface{}{
		"titulo":         "Erro de Integracao Editado",
		"descricao":      "Nova descricao de teste do ticket",
		"status":         "em_atendimento",
		"prioridade":     "alta",
		"usuario_id":     1,
		"categoria_id":   1,
		"responsavel_id": 1,
	}
	w = performRequest("PUT", fmt.Sprintf("/tickets/%d", createdTicket.ID), updatePayload, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 5. Delete
	w = performRequest("DELETE", fmt.Sprintf("/tickets/%d", createdTicket.ID), nil, adminToken)
	if w.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", w.Code)
	}
}

func TestComentariosCRUD(t *testing.T) {
	// 1. List
	w := performRequest("GET", "/comentarios", nil, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", w.Code)
	}
	var comments []pkg.Comentario
	json.NewDecoder(w.Body).Decode(&comments)
	if len(comments) < 7 {
		t.Errorf("Expected at least 7 seed comments, got %d", len(comments))
	}

	// 2. Create (user 1, ticket 1)
	newCommentPayload := map[string]interface{}{
		"conteudo":   "Comentario criado nos testes de integracao",
		"interno":    false,
		"usuario_id": 1,
		"ticket_id":  1,
	}
	w = performRequest("POST", "/comentarios", newCommentPayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdComment pkg.Comentario
	json.NewDecoder(w.Body).Decode(&createdComment)
	if createdComment.ID == 0 || createdComment.Conteudo != "Comentario criado nos testes de integracao" {
		t.Errorf("Created comment mismatch: %+v", createdComment)
	}

	// 3. Get
	w = performRequest("GET", fmt.Sprintf("/comentarios/%d", createdComment.ID), nil, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 4. Update
	updatePayload := map[string]interface{}{
		"conteudo":   "Comentario editado no teste",
		"interno":    true,
		"usuario_id": 1,
		"ticket_id":  1,
	}
	w = performRequest("PUT", fmt.Sprintf("/comentarios/%d", createdComment.ID), updatePayload, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 5. Delete
	w = performRequest("DELETE", fmt.Sprintf("/comentarios/%d", createdComment.ID), nil, adminToken)
	if w.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", w.Code)
	}
}

func TestArquivosCRUD(t *testing.T) {
	// 1. List
	w := performRequest("GET", "/arquivos", nil, adminToken)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", w.Code)
	}
	var files []pkg.Arquivo
	json.NewDecoder(w.Body).Decode(&files)
	if len(files) < 4 {
		t.Errorf("Expected at least 4 seed files, got %d", len(files))
	}

	// 2. Create (requires ticket_id or comentario_id)
	newFilePayload := map[string]interface{}{
		"nome_original": "documento_integracao.pdf",
		"uri":           "/uploads/test/documento_integracao.pdf",
		"tipo_mime":     "application/pdf",
		"tamanho_bytes": 2048,
		"ticket_id":     1,
	}
	w = performRequest("POST", "/arquivos", newFilePayload, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdFile pkg.Arquivo
	json.NewDecoder(w.Body).Decode(&createdFile)
	if createdFile.ID == 0 || createdFile.NomeOriginal != "documento_integracao.pdf" {
		t.Errorf("Created file mismatch: %+v", createdFile)
	}

	// 3. Get
	w = performRequest("GET", fmt.Sprintf("/arquivos/%d", createdFile.ID), nil, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 4. Update
	updatePayload := map[string]interface{}{
		"nome_original": "documento_integracao_atualizado.pdf",
		"uri":           "/uploads/test/documento_integracao_atualizado.pdf",
		"tipo_mime":     "application/pdf",
		"tamanho_bytes": 4096,
		"ticket_id":     1,
	}
	w = performRequest("PUT", fmt.Sprintf("/arquivos/%d", createdFile.ID), updatePayload, adminToken)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	// 5. Delete
	w = performRequest("DELETE", fmt.Sprintf("/arquivos/%d", createdFile.ID), nil, adminToken)
	if w.Code != http.StatusNoContent {
		t.Errorf("Expected 204, got %d", w.Code)
	}
}
