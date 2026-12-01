package home

// ============================================================
// REQUEST
// ============================================================

type HomeRequest struct {
	SalaoID int64 `json:"salao_id"`
}

// ============================================================
// SALÃO
// ============================================================

type Salao struct {
	ID                  int64    `json:"id"`
	Nome                string   `json:"nome"`
	Descricao           *string  `json:"descricao"`
	Slug                string   `json:"slug"`

	Telefone            *string  `json:"telefone"`
	Email               *string  `json:"email"`
	Whatsapp            *string  `json:"whatsapp"`

	SiteURL             *string  `json:"site_url"`
	Instagram           *string  `json:"instagram"`
	Facebook            *string  `json:"facebook"`

	TipoEstabelecimento *string  `json:"tipo_estabelecimento"`

	Endereco            *string  `json:"endereco"`
	Cidade              *string  `json:"cidade"`
	Estado              *string  `json:"estado"`
	CEP                 *string  `json:"cep"`

	Latitude            *float64 `json:"latitude"`
	Longitude           *float64 `json:"longitude"`

	LogoURL             *string  `json:"logo_url"`
	ImgSalao            *string  `json:"img_salao"`
}

// ============================================================
// IMAGENS DO SALÃO
// ============================================================

type ImagemSalao struct {
	ID        int64   `json:"id"`
	URL       string  `json:"url"`
	Descricao *string `json:"descricao"`
	Ordem     int64   `json:"ordem"`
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
// SERVIÇOS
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
// RESPOSTA
// ============================================================

type HomeData struct {
	Textos        map[string]string `json:"textos"`
	Salao         *Salao            `json:"salao"`
	Imagens       []ImagemSalao     `json:"imagens"`
	Profissionais []Profissional    `json:"profissionais"`
	Servicos      []Servico         `json:"servicos"`
}

type HomeResponse struct {
	Success bool      `json:"success"`
	Data    *HomeData `json:"data,omitempty"`
}