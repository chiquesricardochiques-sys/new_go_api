package client_home

import (
	"context"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Buscar(
	ctx context.Context,
	req ClientHomeRequest,
) (*ClientHomeData, error) {

	if req.SalaoID <= 0 || req.IDCliente <= 0 {
		return nil, ErrDadosInvalidos
	}

	// ========================================================
	// SALÃO
	// ========================================================

	salao, err := s.repository.BuscarSalao(
		ctx,
		req.SalaoID,
	)
	if err != nil {
		return nil, err
	}

	// ========================================================
	// TEXTOS
	// ========================================================

	textos, err := s.repository.BuscarTextos(
		ctx,
		req.SalaoID,
	)
	if err != nil {
		return nil, err
	}

	// ========================================================
	// IMAGENS DO SALÃO
	// ========================================================

	imagens, err := s.repository.BuscarImagensSalao(
		ctx,
		req.SalaoID,
	)
	if err != nil {
		return nil, err
	}

	// ========================================================
	// PROFISSIONAIS
	// ========================================================

	profissionais, err := s.repository.BuscarProfissionais(
		ctx,
		req.SalaoID,
	)
	if err != nil {
		return nil, err
	}

	// ========================================================
	// SERVIÇOS DO SALÃO
	// ========================================================

	servicos, err := s.repository.BuscarServicos(
		ctx,
		req.SalaoID,
	)
	if err != nil {
		return nil, err
	}

	// ========================================================
	// PRÓXIMO AGENDAMENTO
	// ========================================================

	proximoAgendamento, err := s.repository.BuscarProximoAgendamento(
		ctx,
		req.SalaoID,
		req.IDCliente,
	)
	if err != nil {
		return nil, err
	}

	// ========================================================
	// RETORNO
	// ========================================================

	return &ClientHomeData{
		Textos:             textos,
		Salao:              salao,
		Imagens:            imagens,
		Profissionais:      profissionais,
		Servicos:           servicos,
		ProximoAgendamento: proximoAgendamento,
	}, nil
}