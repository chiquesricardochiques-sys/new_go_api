package home

import (
	"context"
	"database/sql"
	"errors"
)

var (
	ErrSalaoNaoEncontrado = errors.New("salão não encontrado")
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

// ============================================================
// BUSCAR SALÃO
// ============================================================

func (r *Repository) BuscarSalao(
	ctx context.Context,
	salaoID int64,
) (*Salao, error) {

	const query = `
		SELECT
			id,
			nome,
			descricao,
			slug,
			telefone,
			email,
			whatsapp,
			site_url,
			instagram,
			facebook,
			tipo_estabelecimento,
			endereco,
			cidade,
			estado,
			cep,
			latitude,
			longitude,
			logo_url,
			img_salao
		FROM saloes
		WHERE id = ?
			AND status = 'ativo'
		LIMIT 1
	`

	var salao Salao

	err := r.db.QueryRowContext(
		ctx,
		query,
		salaoID,
	).Scan(
		&salao.ID,
		&salao.Nome,
		&salao.Descricao,
		&salao.Slug,
		&salao.Telefone,
		&salao.Email,
		&salao.Whatsapp,
		&salao.SiteURL,
		&salao.Instagram,
		&salao.Facebook,
		&salao.TipoEstabelecimento,
		&salao.Endereco,
		&salao.Cidade,
		&salao.Estado,
		&salao.CEP,
		&salao.Latitude,
		&salao.Longitude,
		&salao.LogoURL,
		&salao.ImgSalao,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSalaoNaoEncontrado
	}

	if err != nil {
		return nil, err
	}

	return &salao, nil
}

// ============================================================
// BUSCAR TEXTOS PERSONALIZADOS
// ============================================================

func (r *Repository) BuscarTextos(
	ctx context.Context,
	salaoID int64,
) (map[string]string, error) {

	const query = `
		SELECT
			chave,
			conteudo
		FROM textos_salao
		WHERE salao_id = ?
		ORDER BY chave ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		salaoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	textos := make(map[string]string)

	for rows.Next() {
		var (
			chave    string
			conteudo string
		)

		if err := rows.Scan(
			&chave,
			&conteudo,
		); err != nil {
			return nil, err
		}

		textos[chave] = conteudo
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return textos, nil
}

// ============================================================
// BUSCAR IMAGENS DO SALÃO
// ============================================================

func (r *Repository) BuscarImagens(
	ctx context.Context,
	salaoID int64,
) ([]ImagemSalao, error) {

	const query = `
		SELECT
			id,
			url,
			descricao,
			ordem,
			principal
		FROM imagens_salao
		WHERE salao_id = ?
			AND ativo = 1
		ORDER BY
			principal DESC,
			ordem ASC,
			id ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		salaoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	imagens := make([]ImagemSalao, 0)

	for rows.Next() {
		var imagem ImagemSalao

		if err := rows.Scan(
			&imagem.ID,
			&imagem.URL,
			&imagem.Descricao,
			&imagem.Ordem,
			&imagem.Principal,
		); err != nil {
			return nil, err
		}

		imagens = append(
			imagens,
			imagem,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return imagens, nil
}

// ============================================================
// BUSCAR PROFISSIONAIS ATIVOS
// ============================================================

func (r *Repository) BuscarProfissionais(
	ctx context.Context,
	salaoID int64,
) ([]Profissional, error) {

	const query = `
		SELECT
			id,
			nome,
			especialidade,
			foto_url
		FROM profissionais
		WHERE salao_id = ?
			AND status = 'ativo'
			AND deleted_at IS NULL
		ORDER BY nome ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		salaoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	profissionais := make([]Profissional, 0)

	for rows.Next() {
		var profissional Profissional

		if err := rows.Scan(
			&profissional.ID,
			&profissional.Nome,
			&profissional.Especialidade,
			&profissional.FotoURL,
		); err != nil {
			return nil, err
		}

		profissionais = append(
			profissionais,
			profissional,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return profissionais, nil
}

// ============================================================
// BUSCAR SERVIÇOS DO SALÃO
// ============================================================

func (r *Repository) BuscarServicos(
	ctx context.Context,
	salaoID int64,
) ([]Servico, error) {

	const query = `
		SELECT
			ss.id,
			ss.servico_id,
			s.nome,
			s.descricao,
			s.img,
			ss.preco,
			ss.duracao_minutos
		FROM salao_servicos ss

		INNER JOIN servicos s
			ON s.id = ss.servico_id

		WHERE ss.salao_id = ?
			AND ss.status = 'ativo'
			AND s.status = 'ativo'

		ORDER BY s.nome ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		salaoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	servicos := make([]Servico, 0)

	for rows.Next() {
		var servico Servico

		if err := rows.Scan(
			&servico.ID,
			&servico.ServicoID,
			&servico.Nome,
			&servico.Descricao,
			&servico.Img,
			&servico.Preco,
			&servico.DuracaoMinutos,
		); err != nil {
			return nil, err
		}

		servicos = append(
			servicos,
			servico,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return servicos, nil
}