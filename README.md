# Tickets CRUD

# Acessível em:
https://kills-appraisal-patrick-transcripts.trycloudflare.com/
API REST em Go (Chi + GORM + PostgreSQL) para controle de chamados.

##  Como Executar

```bash
# 1. Configurar variáveis de ambiente
cp .env.example .env

# 2. Subir a aplicação e o banco
docker-compose up --build
```
A API estará acessível em `http://localhost:8080`.

---

### Usuários Cadastrados:
| Perfil | Nome | E-mail | Senha |
| :--- | :--- | :--- | :--- |
| **Admin** | Fernanda Rocha | `fernanda.rocha@email.com` | `hash_fernanda` |
| **Técnico** | Daniela Matos | `daniela.matos@email.com` | `hash_daniela` |
| **Técnico** | Eduardo Perez | `eduardo.perez@email.com` | `hash_eduardo` |
| **Cliente** | Ana Lima | `ana.lima@email.com` | `hash_ana` |
| **Cliente** | Bruno Costa | `bruno.costa@email.com` | `hash_bruno` |
| **Cliente** | Carlos Souza | `carlos.souza@email.com` | `hash_carlos` |

---

## 🔌 Endpoints

* `POST /login` - Login (retorna JWT)
* `GET /ping` - Healthcheck

### Rotas Protegidas (enviar `Authorization: Bearer <token>`):
* `/usuarios` (CRUD)
* `/categorias` (CRUD)
* `/responsaveis` (CRUD)
* `/tickets` (CRUD)
* `/comentarios` (CRUD)
* `/arquivos` (CRUD)
