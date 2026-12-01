package home

import (
	"context"
	"errors"
)

var (
	ErrDadosInvalidos = errors.New(
		"salao_id é obrigatório",
	)
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

// ============================================================
// BUSCAR DADOS COMPLETOS DA HOME
// ============================================================

func (s *Service) Buscar(
	ctx context.Context,
	req HomeRequest,
) (*HomeData, error) {

	if req.SalaoID <= 0 {
		return nil, ErrDadosInvalidos
	}

	// --------------------------------------------------------
	// SALÃO
	// --------------------------------------------------------

	salao, err := s.repository.BuscarSalao(
		ctx,
		req.SalaoID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------------
	// TEXTOS
	// --------------------------------------------------------

	textos, err := s.repository.BuscarTextos(
		ctx,
		req.SalaoID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------------
	// IMAGENS
	// --------------------------------------------------------

	imagens, err := s.repository.BuscarImagens(
		ctx,
		req.SalaoID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------------
	// PROFISSIONAIS
	// --------------------------------------------------------

	profissionais, err := s.repository.BuscarProfissionais(
		ctx,
		req.SalaoID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------------
	// SERVIÇOS
	// --------------------------------------------------------

	servicos, err := s.repository.BuscarServicos(
		ctx,
		req.SalaoID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------------
	// RESPOSTA
	// --------------------------------------------------------

	return &HomeData{
		Textos:        textos,
		Salao:         salao,
		Imagens:       imagens,
		Profissionais: profissionais,
		Servicos:      servicos,
	}, nil
}