package client_home

import "errors"

var (
	ErrDadosInvalidos = errors.New(
		"salao_id e id_cliente são obrigatórios",
	)

	ErrSalaoNaoEncontrado = errors.New(
		"salão não encontrado",
	)

	ErrClienteNaoEncontrado = errors.New(
		"cliente não encontrado",
	)
)