package client_home

import "time"

// ============================================================
// REQUEST
// ============================================================

type ClientHomeRequest struct {
	SalaoID   int64 `json:"salao_id"`
	IDCliente int64 `json:"id_cliente"`
}

// ============================================================
// TEXTOS
// ============================================================

type Texto struct {
	Chave    string `json:"chave"`
	Conteudo string `json:"conteudo"`
}

// ============================================================
// SALÃO
// ============================================================

type Salao struct {
	ID        int64    `json:"id"`
	Nome      string   `json:"nome"`
	Telefone  *string  `json:"telefone"`
	Email     *string  `json:"email"`
	Whatsapp  *string  `json:"whatsapp"`
	Endereco  *string  `json:"endereco"`
	Cidade    *string  `json:"cidade"`
	Estado    *string  `json:"estado"`
	CEP       *string  `json:"cep"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	LogoURL   *string  `json:"logo_url"`
	ImgSalao  *string  `json:"img_salao"`
}

// ============================================================
// IMAGENS DO SALÃO
// ============================================================

type ImagemSalao struct {
	ID        int64   `json:"id"`
	URL       string  `json:"url"`
	Descricao *string `json:"descricao"`
	Ordem     int     `json:"ordem"`
	Principal bool    `json:"principal"`
}

// ============================================================
// PROFISSIONAIS
// ============================================================

type Profissional struct {
	ID            int64   `json:"id"`
	Nome          string  `json:"nome"`
	Especialidade *string `json:"especialidade"`
	FotoURL       *string `json:"foto_url"`
}

// ============================================================
// SERVIÇOS DO SALÃO
// ============================================================

type Servico struct {
	ID             int64   `json:"id"`
	ServicoID      int64   `json:"servico_id"`
	Nome           string  `json:"nome"`
	Descricao      *string `json:"descricao"`
	Img            *string `json:"img"`
	Preco          float64 `json:"preco"`
	DuracaoMinutos int64   `json:"duracao_minutos"`
}

// ============================================================
// PRÓXIMO AGENDAMENTO
// ============================================================

type ProximoAgendamento struct {
	ID           int64     `json:"id"`
	Inicio       time.Time `json:"inicio"`
	Fim          time.Time `json:"fim"`
	Status       string    `json:"status"`
	Profissional string    `json:"profissional"`
}

// ============================================================
// DADOS DA HOME
// ============================================================

type ClientHomeData struct {
	Textos             map[string]string  `json:"textos"`
	Salao              *Salao             `json:"salao"`
	Imagens            []ImagemSalao      `json:"imagens"`
	Profissionais      []Profissional     `json:"profissionais"`
	Servicos           []Servico          `json:"servicos"`
	ProximoAgendamento *ProximoAgendamento `json:"proximo_agendamento"`
}

// ============================================================
// RESPONSE
// ============================================================

type ClientHomeResponse struct {
	Success bool             `json:"success"`
	Data    *ClientHomeData  `json:"data,omitempty"`
}