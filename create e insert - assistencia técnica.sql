-- ============================================================
--  Banco de dados II: Controle de Assistência Técnica
--  Compatível com PostgreSQL / pgAdmin 4
--  Estér Frank, Arthur Ramos, Rafael Serafim
-- ============================================================

-- se precisar recriar
DROP TABLE IF EXISTS avaliacao        CASCADE;
DROP TABLE IF EXISTS arquivo          CASCADE;
DROP TABLE IF EXISTS historico_status CASCADE;
DROP TABLE IF EXISTS comentario       CASCADE;
DROP TABLE IF EXISTS ticket           CASCADE;
DROP TABLE IF EXISTS responsavel      CASCADE;
DROP TABLE IF EXISTS categoria        CASCADE;
DROP TABLE IF EXISTS usuario          CASCADE;

-- ============================================================
--  TIPOS ENUMERADOS
-- ============================================================
DO $$ BEGIN
  CREATE TYPE status_ticket    AS ENUM ('aberto','em_atendimento','aguardando_cliente','resolvido','fechado','cancelado');
  CREATE TYPE prioridade_ticket AS ENUM ('baixa','media','alta','critica');
  CREATE TYPE role_usuario     AS ENUM ('cliente','tecnico','admin');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
--  TABELAS
-- ============================================================

-- 1. usuario
CREATE TABLE usuario (
    id          SERIAL       PRIMARY KEY,
    nome        VARCHAR(120) NOT NULL,
    email       VARCHAR(150) NOT NULL UNIQUE,
    telefone    VARCHAR(20),
    senha_hash  VARCHAR(255) NOT NULL,
    role        role_usuario NOT NULL DEFAULT 'cliente',
    ativo       BOOLEAN      NOT NULL DEFAULT TRUE,
    criado_em   TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- 2. categoria
CREATE TABLE categoria (
    id        SERIAL       PRIMARY KEY,
    nome      VARCHAR(80)  NOT NULL UNIQUE,
    descricao TEXT
);

-- 3. responsavel
-- um usuario com role 'tecnico' ou 'admin' pode ter um perfil de responsavel
CREATE TABLE responsavel (
    id           SERIAL       PRIMARY KEY,
    cargo        VARCHAR(80)  NOT NULL,
    especialidade VARCHAR(120),
    usuario_id   INT          NOT NULL UNIQUE REFERENCES usuario(id) ON DELETE CASCADE
);

-- 4. ticket
CREATE TABLE ticket (
    id             SERIAL           PRIMARY KEY,
    titulo         VARCHAR(200)     NOT NULL,
    descricao      TEXT             NOT NULL,
    status         status_ticket    NOT NULL DEFAULT 'aberto',
    prioridade     prioridade_ticket NOT NULL DEFAULT 'media',
    usuario_id     INT              NOT NULL REFERENCES usuario(id) ON DELETE RESTRICT,
    responsavel_id INT              REFERENCES responsavel(id) ON DELETE SET NULL,
    categoria_id   INT              REFERENCES categoria(id)  ON DELETE SET NULL,
    criado_em      TIMESTAMP        NOT NULL DEFAULT NOW(),
    atualizado_em  TIMESTAMP        NOT NULL DEFAULT NOW(),
    fechado_em     TIMESTAMP
);

-- 5. comentario
CREATE TABLE comentario (
    id         SERIAL    PRIMARY KEY,
    conteudo   TEXT      NOT NULL,
    interno    BOOLEAN   NOT NULL DEFAULT FALSE,  -- TRUE = visível só para técnicos
    usuario_id INT       NOT NULL REFERENCES usuario(id)  ON DELETE RESTRICT,
    ticket_id  INT       NOT NULL REFERENCES ticket(id)   ON DELETE CASCADE,
    criado_em  TIMESTAMP NOT NULL DEFAULT NOW()
);

-- 6. arquivo
-- pode estar ligado a um comentário ou diretamente ao ticket (opcionais)
CREATE TABLE arquivo (
    id             SERIAL       PRIMARY KEY,
    nome_original  VARCHAR(255) NOT NULL,
    uri            VARCHAR(500) NOT NULL,
    tipo_mime      VARCHAR(100),
    tamanho_bytes  INT,
    comentario_id  INT          REFERENCES comentario(id) ON DELETE CASCADE,
    ticket_id      INT          REFERENCES ticket(id)     ON DELETE CASCADE,
    criado_em      TIMESTAMP    NOT NULL DEFAULT NOW(),
    CONSTRAINT arquivo_tem_dono CHECK (
        comentario_id IS NOT NULL OR ticket_id IS NOT NULL
    )
);

-- 7. historico_status
CREATE TABLE historico_status (
    id              SERIAL        PRIMARY KEY,
    status_anterior status_ticket,
    status_novo     status_ticket NOT NULL,
    motivo          TEXT,
    ticket_id       INT           NOT NULL REFERENCES ticket(id)      ON DELETE CASCADE,
    responsavel_id  INT           REFERENCES responsavel(id) ON DELETE SET NULL,
    alterado_em     TIMESTAMP     NOT NULL DEFAULT NOW()
);

-- 8. avaliacao
--    Cliente avalia o atendimento após o ticket ser fechado/resolvido
CREATE TABLE avaliacao (
    id         SERIAL    PRIMARY KEY,
    nota       SMALLINT  NOT NULL CHECK (nota BETWEEN 1 AND 5),
    observacao TEXT,
    ticket_id  INT       NOT NULL UNIQUE REFERENCES ticket(id) ON DELETE CASCADE,
    usuario_id INT       NOT NULL REFERENCES usuario(id)       ON DELETE RESTRICT,
    criado_em  TIMESTAMP NOT NULL DEFAULT NOW()
);

-- ============================================================
--  ÍNDICES
-- ============================================================
CREATE INDEX idx_ticket_usuario     ON ticket(usuario_id);
CREATE INDEX idx_ticket_responsavel ON ticket(responsavel_id);
CREATE INDEX idx_ticket_status      ON ticket(status);
CREATE INDEX idx_comentario_ticket  ON comentario(ticket_id);
CREATE INDEX idx_historico_ticket   ON historico_status(ticket_id);
CREATE INDEX idx_arquivo_ticket     ON arquivo(ticket_id);
CREATE INDEX idx_arquivo_comentario ON arquivo(comentario_id);

-- ============================================================
--  INSERTS
-- ============================================================

-- Categorias
INSERT INTO categoria (nome, descricao) VALUES
  ('Hardware',        'Problemas físicos em equipamentos'),
  ('Software',        'Erros em sistemas operacionais e aplicativos'),
  ('Rede',            'Conectividade, roteadores e switches'),
  ('Impressora',      'Manutenção e suprimentos de impressoras'),
  ('Elétrica',        'Fonte de alimentação e instalações elétricas'),
  ('Segurança',       'Vírus, invasões e controle de acesso');

-- Usuários
INSERT INTO usuario (nome, email, telefone, senha_hash, role) VALUES
  ('Ana Lima',       'ana.lima@email.com',       '(48) 99101-1111', 'hash_ana',       'cliente'),
  ('Bruno Costa',    'bruno.costa@email.com',    '(48) 99101-2222', 'hash_bruno',     'cliente'),
  ('Carlos Souza',   'carlos.souza@email.com',   '(48) 99101-3333', 'hash_carlos',    'cliente'),
  ('Daniela Matos',  'daniela.matos@email.com',  '(48) 99101-4444', 'hash_daniela',   'tecnico'),
  ('Eduardo Perez',  'eduardo.perez@email.com',  '(48) 99101-5555', 'hash_eduardo',   'tecnico'),
  ('Fernanda Rocha', 'fernanda.rocha@email.com', '(48) 99101-6666', 'hash_fernanda',  'admin');

-- Responsáveis (técnicos e admin)
INSERT INTO responsavel (cargo, especialidade, usuario_id) VALUES
  ('Técnico N1', 'Hardware e impressoras',   4),
  ('Técnico N2', 'Redes e segurança',        5),
  ('Administrador', 'Gestão geral',          6);

-- Tickets
INSERT INTO ticket (titulo, descricao, status, prioridade, usuario_id, responsavel_id, categoria_id) VALUES
  ('Computador não liga',
   'Ao pressionar o botão power nada acontece, nem a luz de standby acende.',
   'em_atendimento', 'alta', 1, 1, 1),

  ('Sistema travando ao abrir Excel',
   'Toda vez que abro planilhas grandes o sistema congela por 2-3 minutos.',
   'aberto', 'media', 2, NULL, 2),

  ('Sem acesso à internet',
   'Desde ontem à tarde perdi o acesso, outros computadores da rede funcionam normalmente.',
   'em_atendimento', 'alta', 3, 2, 3),

  ('Impressora imprimindo com listras',
   'As impressões saem com listras horizontais brancas, já tentei limpar os cabeçotes.',
   'aguardando_cliente', 'baixa', 1, 1, 4),

  ('Suspeita de vírus',
   'O antivírus emitiu alertas sobre arquivos suspeitos na pasta de downloads.',
   'aberto', 'critica', 2, NULL, 6),

  ('Notebook com bateria que não carrega',
   'O notebook só funciona na tomada, a bateria não acusa carga mesmo com novo carregador.',
   'resolvido', 'media', 3, 2, 1);

-- Comentários
INSERT INTO comentario (conteudo, interno, usuario_id, ticket_id) VALUES
  ('Olá! Já recebi seu chamado e vou verificar o equipamento hoje à tarde.', FALSE, 4, 1),
  ('Trouxe o computador ao balcão. Vou abri-lo para verificar a fonte.', TRUE, 4, 1),
  ('Tentei atualizar drivers mas o travamento persiste.', FALSE, 2, 2),
  ('Problema pode ser memória RAM insuficiente. Preciso verificar as specs.', TRUE, 5, 2),
  ('Testei o cabo de rede e o sinal está chegando normal no patch panel.', TRUE, 5, 3),
  ('Solicitamos que o cliente traga o cartucho para comparação.', FALSE, 4, 4),
  ('Bateria foi substituída. Cliente pode retirar o equipamento.', FALSE, 5, 6);

-- Arquivos
INSERT INTO arquivo (nome_original, uri, tipo_mime, tamanho_bytes, ticket_id, comentario_id) VALUES
  ('foto_computador.jpg',   '/uploads/tickets/1/foto_computador.jpg',   'image/jpeg',       843200, 1, NULL),
  ('listras_impressao.png', '/uploads/tickets/4/listras_impressao.png', 'image/png',        512000, 4, NULL),
  ('log_antivirus.txt',     '/uploads/comentarios/5/log_antivirus.txt', 'text/plain',        18432, NULL, 4),
  ('diagnostico_rede.pdf',  '/uploads/comentarios/5/diagnostico_rede.pdf','application/pdf',256000, 3, 5);

-- Histórico de status
INSERT INTO historico_status (status_anterior, status_novo, motivo, ticket_id, responsavel_id) VALUES
  (NULL,               'aberto',           'Ticket criado pelo cliente',                    1, NULL),
  ('aberto',           'em_atendimento',   'Técnico assumiu o chamado',                     1, 1),
  (NULL,               'aberto',           'Ticket criado pelo cliente',                    2, NULL),
  (NULL,               'aberto',           'Ticket criado pelo cliente',                    3, NULL),
  ('aberto',           'em_atendimento',   'Técnico iniciou diagnóstico',                   3, 2),
  (NULL,               'aberto',           'Ticket criado pelo cliente',                    4, NULL),
  ('aberto',           'aguardando_cliente','Aguardando retorno do cliente com cartucho',   4, 1),
  (NULL,               'aberto',           'Ticket criado pelo cliente',                    5, NULL),
  (NULL,               'aberto',           'Ticket criado pelo cliente',                    6, NULL),
  ('aberto',           'em_atendimento',   'Técnico iniciou diagnóstico de bateria',        6, 2),
  ('em_atendimento',   'resolvido',        'Bateria substituída com sucesso',               6, 2);

-- Avaliação
INSERT INTO avaliacao (nota, observacao, ticket_id, usuario_id) VALUES
  (5, 'Atendimento excelente, resolvido rapidamente!', 6, 3);