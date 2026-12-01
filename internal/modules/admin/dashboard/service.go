
package dashboard

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrSalaoInvalido = errors.New("id_salao inválido")
var ErrAnoInvalido = errors.New("ano inválido")

type Service struct {
	repository *Repository
	location   *time.Location
}

func NewService(repository *Repository) *Service {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		location = time.FixedZone("BRT", -3*60*60)
	}

	return &Service{
		repository: repository,
		location:   location,
	}
}

func dataLocalAgora(location *time.Location) time.Time {
	agora := time.Now().In(location)

	return time.Date(
		agora.Year(), agora.Month(), agora.Day(),
		0, 0, 0, 0, location,
	)
}

func inicioDaSemana(data time.Time) time.Time {
	diasDesdeSegunda := (int(data.Weekday()) + 6) % 7
	return data.AddDate(0, 0, -diasDesdeSegunda)
}

// ============================================================
// COMPLETAR OS 12 MESES
// ============================================================

func completarAgendamentosPorMes(
	ano int,
	dados []AgendamentosPorMes,
) []AgendamentosPorMes {
	meses := make([]AgendamentosPorMes, 12)

	for mes := 1; mes <= 12; mes++ {
		meses[mes-1] = AgendamentosPorMes{
			Ano:     int64(ano),
			Mes:     int64(mes),
			Periodo: fmt.Sprintf("%04d-%02d", ano, mes),
		}
	}

	for _, item := range dados {
		if item.Mes < 1 || item.Mes > 12 {
			continue
		}

		item.Periodo = fmt.Sprintf("%04d-%02d", ano, item.Mes)
		meses[item.Mes-1] = item
	}

	return meses
}

// ============================================================
// RESUMO PADRÃO
// ============================================================

func (s *Service) Resumo(
	ctx context.Context,
	idSalao int64,
) (*ResumoResponse, error) {
	hoje := dataLocalAgora(s.location)

	return s.ResumoComFiltro(ctx, idSalao, hoje.Year(), "todos")
}

// ============================================================
// RESUMO COM FILTROS
// ============================================================

func (s *Service) ResumoComFiltro(
	ctx context.Context,
	idSalao int64,
	ano int,
	status string,
) (*ResumoResponse, error) {
	if idSalao <= 0 {
		return nil, ErrSalaoInvalido
	}

	hoje := dataLocalAgora(s.location)

	if ano == 0 {
		ano = hoje.Year()
	}

	if ano < 2000 || ano > 2100 {
		return nil, ErrAnoInvalido
	}

	if status == "" {
		status = "todos"
	}

	statusPermitidos := map[string]bool{
		"todos":          true,
		"pendente":       true,
		"confirmado":     true,
		"concluido":      true,
		"cancelado":      true,
		"nao_compareceu": true,
	}

	if !statusPermitidos[status] {
		return nil, fmt.Errorf("status inválido: %s", status)
	}

	amanha := hoje.AddDate(0, 0, 1)

	inicioSemana := inicioDaSemana(hoje)
	fimSemana := inicioSemana.AddDate(0, 0, 7)

	inicioMes := time.Date(
		hoje.Year(), hoje.Month(), 1,
		0, 0, 0, 0, s.location,
	)
	inicioProximoMes := inicioMes.AddDate(0, 1, 0)

	totalHoje, err := s.repository.ContarAgendamentos(
		ctx, idSalao, hoje, amanha,
	)
	if err != nil {
		return nil, err
	}

	totalSemana, err := s.repository.ContarAgendamentos(
		ctx, idSalao, inicioSemana, fimSemana,
	)
	if err != nil {
		return nil, err
	}

	totalMes, err := s.repository.ContarAgendamentos(
		ctx, idSalao, inicioMes, inicioProximoMes,
	)
	if err != nil {
		return nil, err
	}

	faturamentoHoje, err := s.repository.CalcularFaturamento(
		ctx, idSalao, hoje, amanha,
	)
	if err != nil {
		return nil, err
	}

	faturamentoSemana, err := s.repository.CalcularFaturamento(
		ctx, idSalao, inicioSemana, fimSemana,
	)
	if err != nil {
		return nil, err
	}

	faturamentoMes, err := s.repository.CalcularFaturamento(
		ctx, idSalao, inicioMes, inicioProximoMes,
	)
	if err != nil {
		return nil, err
	}

	faturamentoPorMes, err := s.repository.FaturamentoPorMes(
		ctx, idSalao,
	)
	if err != nil {
		return nil, err
	}

	agendamentosPorMes, err := s.repository.AgendamentosPorMes(
		ctx, idSalao, ano, status,
	)
	if err != nil {
		return nil, err
	}

	agendamentosPorMes = completarAgendamentosPorMes(
		ano, agendamentosPorMes,
	)

	profissionais, err := s.repository.ContarPorProfissional(
		ctx,
		idSalao,
		hoje,
		amanha,
		inicioSemana,
		fimSemana,
	)
	if err != nil {
		return nil, err
	}

	return &ResumoResponse{
		Agendamentos: AgendamentosResumo{
			Hoje:   totalHoje,
			Semana: totalSemana,
			Mes:    totalMes,
		},
		Faturamento: FaturamentoResumo{
			Hoje:   faturamentoHoje,
			Semana: faturamentoSemana,
			Mes:    faturamentoMes,
		},
		FaturamentoMes:     faturamentoPorMes,
		AgendamentosPorMes: agendamentosPorMes,
		Profissionais:      profissionais,
	}, nil
}
