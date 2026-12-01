package home

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func responderJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

// ============================================================
// HOME
// ============================================================

func (h *Handler) Home(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		responderJSON(
			w,
			http.StatusMethodNotAllowed,
			map[string]any{
				"success": false,
				"message": "Método não permitido.",
			},
		)
		return
	}

	var req HomeRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"success": false,
				"message": "JSON inválido.",
			},
		)
		return
	}

	data, err := h.service.Buscar(
		r.Context(),
		req,
	)

	if err != nil {
		switch {
		case errors.Is(err, ErrDadosInvalidos):

			responderJSON(
				w,
				http.StatusBadRequest,
				map[string]any{
					"success": false,
					"message": "salao_id é obrigatório.",
				},
			)

		case errors.Is(err, ErrSalaoNaoEncontrado):

			responderJSON(
				w,
				http.StatusNotFound,
				map[string]any{
					"success": false,
					"message": "Salão não encontrado ou inativo.",
				},
			)

		default:

			responderJSON(
				w,
				http.StatusInternalServerError,
				map[string]any{
					"success": false,
					"message": "Erro interno ao carregar a Home.",
				},
			)
		}

		return
	}

	responderJSON(
		w,
		http.StatusOK,
		HomeResponse{
			Success: true,
			Data:    data,
		},
	)
}