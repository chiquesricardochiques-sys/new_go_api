
package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ============================================================
// AGENDAMENTOS
// ============================================================

func (r *Repository) ContarAgendamentos(
	ctx context.Context,
	idSalao int64,
	inicio time.Time,
	fim time.Time,
) (int64, error) {
	const query = `
		SELECT COUNT(*)
		FROM agendamentos
		WHERE salao_id = ?
		  AND inicio >= ?
		  AND inicio < ?
		  AND status <> 'cancelado'
	`

	var total int64
	err := r.db.QueryRowContext(
		ctx, query, idSalao, inicio, fim,
	).Scan(&total)

	if err != nil {
		return 0, err
	}

	return total, nil
}

// ============================================================
// FATURAMENTO
// ============================================================

func (r *Repository) CalcularFaturamento(
	ctx context.Context,
	idSalao int64,
	inicio time.Time,
	fim time.Time,
) (float64, error) {
	const query = `
		SELECT COALESCE(
			SUM(spa.preco_unitario * spa.quantidade), 0
		)
		FROM agendamentos a
		INNER JOIN servico_por_agendamento spa
			ON spa.agendamento_id = a.id
		WHERE a.salao_id = ?
		  AND a.status = 'concluido'
		  AND a.inicio >= ?
		  AND a.inicio < ?
	`

	var faturamento float64
	err := r.db.QueryRowContext(
		ctx, query, idSalao, inicio, fim,
	).Scan(&faturamento)

	if err != nil {
		return 0, err
	}

	return faturamento, nil
}

// ============================================================
// FATURAMENTO POR MÊS
// ============================================================


func (r *Repository) FaturamentoPorMes(
	ctx context.Context,
	idSalao int64,
) ([]FaturamentoPorMes, error) {
	const query = `
		SELECT
			YEAR(a.inicio),
			MONTH(a.inicio),
			DATE_FORMAT(a.inicio, '%Y-%m'),
			COALESCE(
				SUM(spa.preco_unitario * spa.quantidade),
				0
			)
		FROM agendamentos a
		INNER JOIN servico_por_agendamento spa
			ON spa.agendamento_id = a.id
		WHERE a.salao_id = ?
		  AND a.status = 'concluido'
		GROUP BY
			YEAR(a.inicio),
			MONTH(a.inicio),
			DATE_FORMAT(a.inicio, '%Y-%m')
		ORDER BY
			YEAR(a.inicio),
			MONTH(a.inicio)
	`

	rows, err := r.db.QueryContext(ctx, query, idSalao)
	if err != nil {
		return nil, fmt.Errorf(
			"erro ao consultar faturamento por mês: %w",
			err,
		)
	}
	defer rows.Close()

	resultado := make([]FaturamentoPorMes, 0)

	for rows.Next() {
		var item FaturamentoPorMes

		if err := rows.Scan(
			&item.Ano,
			&item.Mes,
			&item.Periodo,
			&item.Faturamento,
		); err != nil {
			return nil, fmt.Errorf(
				"erro ao ler faturamento por mês: %w",
				err,
			)
		}

		resultado = append(resultado, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"erro ao percorrer faturamento por mês: %w",
			err,
		)
	}

	return resultado, nil
}


// ============================================================
// PROFISSIONAIS
// ============================================================

func (r *Repository) ContarPorProfissional(
	ctx context.Context,
	idSalao int64,
	inicioHoje time.Time,
	fimHoje time.Time,
	inicioSemana time.Time,
	fimSemana time.Time,
) ([]ProfissionalResumo, error) {
	const query = `
		SELECT
			p.id,
			p.nome,
			COALESCE(p.especialidade, ''),
			COALESCE(p.foto_url, ''),
			COUNT(
				CASE
					WHEN a.inicio >= ? AND a.inicio < ?
					 AND a.status <> 'cancelado'
					THEN 1
				END
			),
			COUNT(
				CASE
					WHEN a.inicio >= ? AND a.inicio < ?
					 AND a.status <> 'cancelado'
					THEN 1
				END
			)
		FROM profissionais p
		LEFT JOIN agendamentos a
			ON a.profissional_id = p.id
			AND a.salao_id = p.salao_id
			AND a.inicio >= ?
			AND a.inicio < ?
		WHERE p.salao_id = ?
		  AND p.status = 'ativo'
		  AND p.deleted_at IS NULL
		GROUP BY p.id, p.nome, p.especialidade, p.foto_url
		ORDER BY p.nome ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		inicioHoje,
		fimHoje,
		inicioSemana,
		fimSemana,
		inicioSemana,
		fimSemana,
		idSalao,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]ProfissionalResumo, 0)

	for rows.Next() {
		var item ProfissionalResumo

		if err := rows.Scan(
			&item.ProfissionalID,
			&item.Nome,
			&item.Especialidade,
			&item.FotoURL,
			&item.TotalHoje,
			&item.TotalSemana,
		); err != nil {
			return nil, err
		}

		resultado = append(resultado, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return resultado, nil
}

// ============================================================
// AGENDAMENTOS POR MÊS
// ============================================================

func (r *Repository) AgendamentosPorMes(
	ctx context.Context,
	idSalao int64,
	ano int,
	status string,
) ([]AgendamentosPorMes, error) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		location = time.FixedZone("BRT", -3*60*60)
	}

	inicio := time.Date(ano, 1, 1, 0, 0, 0, 0, location)
	fim := inicio.AddDate(1, 0, 0)

	const query = `
		SELECT
			? AS ano,
			m.mes,
			COUNT(a.id) AS total,

			COALESCE(SUM(CASE
				WHEN a.status = 'pendente' THEN 1 ELSE 0
			END), 0),

			COALESCE(SUM(CASE
				WHEN a.status = 'confirmado' THEN 1 ELSE 0
			END), 0),

			COALESCE(SUM(CASE
				WHEN a.status = 'concluido' THEN 1 ELSE 0
			END), 0),

			COALESCE(SUM(CASE
				WHEN a.status = 'cancelado' THEN 1 ELSE 0
			END), 0),

			COALESCE(SUM(CASE
				WHEN a.status = 'nao_compareceu' THEN 1 ELSE 0
			END), 0)

		FROM (
			SELECT 1 AS mes UNION ALL SELECT 2 UNION ALL
			SELECT 3 UNION ALL SELECT 4 UNION ALL
			SELECT 5 UNION ALL SELECT 6 UNION ALL
			SELECT 7 UNION ALL SELECT 8 UNION ALL
			SELECT 9 UNION ALL SELECT 10 UNION ALL
			SELECT 11 UNION ALL SELECT 12
		) AS m

		LEFT JOIN agendamentos a
			ON MONTH(a.inicio) = m.mes
			AND a.salao_id = ?
			AND a.inicio >= ?
			AND a.inicio < ?
			AND (? = 'todos' OR a.status = ?)

		GROUP BY m.mes
		ORDER BY m.mes
	`

	statusPermitidos := map[string]bool{
		"todos":          true,
		"pendente":       true,
		"confirmado":     true,
		"concluido":      true,
		"cancelado":      true,
		"nao_compareceu": true,
	}

	if status == "" {
		status = "todos"
	}

	if !statusPermitidos[status] {
		return nil, fmt.Errorf("status inválido: %s", status)
	}

	rows, err := r.db.QueryContext(
		ctx,
		query,
		ano,
		idSalao,
		inicio,
		fim,
		status,
		status,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]AgendamentosPorMes, 0, 12)

	for rows.Next() {
		var item AgendamentosPorMes

		if err := rows.Scan(
			&item.Ano,
			&item.Mes,
			&item.Total,
			&item.Pendente,
			&item.Confirmado,
			&item.Concluido,
			&item.Cancelado,
			&item.NaoCompareceu,
		); err != nil {
			return nil, err
		}

		resultado = append(resultado, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return resultado, nil
}
