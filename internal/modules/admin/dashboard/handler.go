
package dashboard

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		responder(w, http.StatusMethodNotAllowed, map[string]any{
			"success": false,
			"message": "Método não permitido.",
		})
		return
	}

	var (
		idSalao int64
		ano     int
		status  string
	)

	query := r.URL.Query()

	valorSalao := strings.TrimSpace(query.Get("id_salao"))
	valorAno := strings.TrimSpace(query.Get("ano"))
	status = strings.TrimSpace(query.Get("status"))

	if valorSalao != "" {
		id, err := strconv.ParseInt(valorSalao, 10, 64)
		if err != nil || id <= 0 {
			responder(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "id_salao inválido.",
			})
			return
		}
		idSalao = id
	}

	if valorAno != "" {
		valor, err := strconv.Atoi(valorAno)
		if err != nil {
			responder(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "Ano inválido.",
			})
			return
		}
		ano = valor
	}

	// Compatibilidade com requisições POST antigas.
	if r.Method == http.MethodPost && r.Body != nil {
		var body struct {
			IDSalao int64  `json:"id_salao"`
			Ano     int    `json:"ano"`
			Status  string `json:"status"`
		}

		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil && !errors.Is(err, io.EOF) {
			responder(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "Corpo da requisição inválido.",
			})
			return
		}

		if idSalao == 0 {
			idSalao = body.IDSalao
		}
		if ano == 0 {
			ano = body.Ano
		}
		if status == "" {
			status = strings.TrimSpace(body.Status)
		}
	}

	if idSalao <= 0 {
		responder(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "id_salao é obrigatório.",
		})
		return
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
		responder(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Status inválido.",
		})
		return
	}

	resumo, err := h.service.ResumoComFiltro(
		r.Context(),
		idSalao,
		ano,
		status,
	)

	if err != nil {
		if errors.Is(err, ErrSalaoInvalido) ||
			errors.Is(err, ErrAnoInvalido) {
			responder(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		log.Printf("Erro ao carregar dashboard: %v", err)

		responder(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"message": "Erro ao carregar dashboard.",
		})
		return
	}

	// Garante que o campo exista como array JSON, mesmo sem registros.
	if resumo.AgendamentosPorMes == nil {
		resumo.AgendamentosPorMes = make([]AgendamentosPorMes, 0)
	}
	if resumo.FaturamentoMes == nil {
		resumo.FaturamentoMes = make([]FaturamentoPorMes, 0)
	}
	if resumo.Profissionais == nil {
		resumo.Profissionais = make([]ProfissionalResumo, 0)
	}

	responder(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    resumo,
	})
}

func responder(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Erro ao escrever resposta HTTP: %v", err)
	}
}
