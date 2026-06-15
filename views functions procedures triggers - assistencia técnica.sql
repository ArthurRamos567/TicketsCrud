-- ============================================================
--  Banco de dados II: Controle de Assistência Técnica
--  Compatível com PostgreSQL / pgAdmin 4
--  Estér Frank, Arthur Ramos, Rafael Serafim
-- ============================================================

-- ============================================================
-- VIEW: mostrar todas as informações importantes de um ticket em uma única consulta
-- ============================================================

CREATE OR REPLACE VIEW vw_tickets_completo AS
	SELECT
		t.id AS id_ticket,
		t.titulo AS id_titulo,
		t.status AS status_ticket,
		t.prioridade AS prioridade_ticket,
		uc.nome AS nome_cliente,
		uc.email AS email_cliente,
		ur.nome AS nome_responsavel,
		r.cargo AS cargo_responsavel,
		c.nome AS categoria_nome,
	    t.criado_em
	FROM ticket t JOIN usuario uc
    	ON t.usuario_id = uc.id
		LEFT JOIN responsavel r
    	ON t.responsavel_id = r.id
		LEFT JOIN usuario ur
    	ON r.usuario_id = ur.id
		LEFT JOIN categoria c
    	ON t.categoria_id = c.id;

SELECT * FROM vw_tickets_completo;

-- ============================================================
--VIEW: mostrar quantos tickets cada técnico/admin está atendendo
-- ============================================================

CREATE OR REPLACE VIEW vw_desempenho_responsavel AS
	SELECT
		r.id,
		u.nome AS responsavel_nome,
		r.cargo AS responsavel_cargo,
		COUNT(t.id) AS tickets_atribuidos,
		COUNT(CASE
				WHEN t.status IN ('resolvido', 'fechado')
				THEN 1
			  END) AS tickets_resolvidos
	FROM responsavel r
		JOIN usuario u
    	ON r.usuario_id = u.id
		LEFT JOIN ticket t
    	ON r.id = t.responsavel_id
	GROUP BY 
		r.id,
		u.nome,
		r.cargo;

SELECT * FROM vw_desempenho_responsavel;

-- ============================================================
-- 	VIEW: relacionar avaliações com ticket e cliente
-- ============================================================

CREATE OR REPLACE VIEW vw_avaliacoes_atendimento AS
	SELECT
		a.id AS avalicao_id,
		a.nota AS nota_avaliacao,
		a.observacao AS observacao_avaliacao,
		t.titulo AS ticket_titulo,
		uc.nome AS usuario_nome,
		ur.nome AS responsavel_nome,
		a.criado_em
	FROM avaliacao a
		JOIN ticket t
    	ON a.ticket_id = t.id
		JOIN usuario uc
	    ON a.usuario_id = uc.id
		LEFT JOIN responsavel r
    	ON t.responsavel_id = r.id
		LEFT JOIN usuario ur
    	ON r.usuario_id = ur.id;

SELECT * FROM vw_avaliacoes_atendimento;

-- ============================================================
-- FUNCTION: receber o id do usuário e retornar quantos tickets ele abriu
-- ============================================================

CREATE OR REPLACE FUNCTION
	total_tickets_usuario(
		id_usuario INT
	)
RETURNS INT
AS $$
DECLARE
	qtde INT;
BEGIN
	SELECT COUNT(id) INTO qtde
	FROM ticket
	WHERE usuario_id = id_usuario;

	RETURN qtde;
END;
$$ LANGUAGE plpgsql;

SELECT total_tickets_usuario(1);

-- ============================================================
-- FUNCTION: receber o id de um responsável e retornar a média das avaliações
-- ============================================================

CREATE OR REPLACE FUNCTION
	media_avaliacao_responsavel(
		p_responsavel_id INT
	)
RETURNS NUMERIC(4,2)
LANGUAGE plpgsql
AS $$
DECLARE
	media NUMERIC(4,2);
BEGIN
	SELECT AVG(a.nota) INTO media
	FROM avaliacao a 
		JOIN ticket t
		ON a.ticket_id = t.id
	WHERE t.responsavel_id = p_responsavel_id;

	RETURN media;
END;
$$;

SELECT media_avaliacao_responsavel(2);

-- ============================================================
-- PROCEDURE: recebe ids e atribui ao responsável
-- ============================================================

CREATE OR REPLACE PROCEDURE 
	atribuir_responsavel(
		id_ticket INT,
		id_responsavel INT
	)
LANGUAGE plpgsql
AS $$
BEGIN
	UPDATE ticket
	SET responsavel_id = id_responsavel,
		status = 'em_atendimento'
	WHERE id = id_ticket;
END;
$$;

CALL atribuir_responsavel(5,2);

-- ============================================================
--  TRIGGER: atualiza ticket.atualizado_em automaticamente
-- ============================================================

CREATE OR REPLACE FUNCTION fn_atualiza_ticket_ts()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.atualizado_em := NOW();
    IF NEW.status IN ('resolvido','fechado','cancelado') AND OLD.status NOT IN ('resolvido','fechado','cancelado') THEN
        NEW.fechado_em := NOW();
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_atualiza_ticket
BEFORE UPDATE ON ticket
FOR EACH ROW EXECUTE FUNCTION fn_atualiza_ticket_ts();

-- ============================================================
-- TRIGGER: sempre que o status de um ticket mudar ou ser inserido, já registra em historico_status
-- ============================================================

CREATE OR REPLACE FUNCTION
	registrar_historico_status()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
	IF OLD.status IS DISTINCT FROM NEW.status THEN
		INSERT INTO historico_status(status_anterior, status_novo, ticket_id)
		VALUES (OLD.status, NEW.status, NEW.id);
	END IF;
	RETURN NEW;
END;
$$;

CREATE TRIGGER
	trg_historico_status
AFTER UPDATE ON ticket
FOR EACH ROW
EXECUTE FUNCTION registrar_historico_status();

-- ============================================================
-- TRIGGER: atualizar automaticamente quando for fechado ou resolvido
-- ============================================================

CREATE OR REPLACE FUNCTION
	fn_data_fechamento()
RETURNS TRIGGER
AS $$
BEGIN
	IF NEW.status IN ('resolvido', 'fechado', 'cancelado')
	AND OLD.status IS DISTINCT FROM NEW.status THEN
		NEW.fechado_em := NOW();

	END IF;
	RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER
	trg_data_fechamento
BEFORE UPDATE ON ticket
FOR EACH ROW
EXECUTE FUNCTION fn_data_fechamento();
