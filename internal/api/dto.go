package api

// DTO JSON : contrat avec l'UI, découplé du domaine

type selectionRequest struct {
	Beneficiary int `json:"beneficiary"`
	Situation   int `json:"situation"`
}

type actDTO struct {
	Code      string   `json:"code"`
	Date      string   `json:"date"`
	Quantity  int      `json:"quantity"`
	CoefX100  int      `json:"coefX100"`
	Modifiers []string `json:"modifiers"`
	FeeCents  int64    `json:"feeCents"`
}

type inputRequest struct {
	Acts       []actDTO `json:"acts"`
	ThirdParty bool     `json:"thirdParty"`
}
