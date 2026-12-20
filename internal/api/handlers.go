package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

// Handlers de l'API JSON, sans état : décodent la requête, ouvrent les jetons,
// appellent l'orchestrateur, scellent et encodent la réponse.

// Erreur d'un appel : statut HTTP et message pour le client
type apiError struct {
	status int
	err    error
}

func (e *apiError) Error() string { return e.err.Error() }

func badRequest(err error) error { return &apiError{http.StatusBadRequest, err} }

// POST /api/cps : lit la CPS, une entrée scellée par situation de facturation
func (s *Server) readCPS(w http.ResponseWriter, r *http.Request) {
	list, err := s.orch.ReadCPS(r.Context())
	if err != nil {
		writeError(w, &apiError{http.StatusBadGateway, err})
		return
	}
	out := cpsResponse{Situations: []sealed[domain.Practitioner]{}}
	for _, p := range list {
		tok, err := s.seal.seal(sealPractitioner, p)
		if err != nil {
			writeError(w, err)
			return
		}
		out.Situations = append(out.Situations, sealed[domain.Practitioner]{p, tok})
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/vitale : lit la carte Vitale, une entrée scellée par bénéficiaire
func (s *Server) readVitale(w http.ResponseWriter, r *http.Request) {
	list, err := s.orch.ReadVitale(r.Context())
	if err != nil {
		writeError(w, &apiError{http.StatusBadGateway, err})
		return
	}
	out := vitaleResponse{Beneficiaries: []sealed[domain.Beneficiary]{}}
	for _, b := range list {
		tok, err := s.seal.seal(sealBeneficiary, b)
		if err != nil {
			writeError(w, err)
			return
		}
		out.Beneficiaries = append(out.Beneficiaries, sealed[domain.Beneficiary]{b, tok})
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/rights : consulte ADRi, renvoie le bénéficiaire enrichi et rescellé
func (s *Server) checkRights(w http.ResponseWriter, r *http.Request) {
	var req rightsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	var b domain.Beneficiary
	if err := s.seal.open(sealBeneficiary, req.Beneficiary, &b); err != nil {
		writeError(w, &apiError{http.StatusForbidden, err})
		return
	}
	at, err := parseDate(req.Date, s.seal.now())
	if err != nil {
		writeError(w, badRequest(err))
		return
	}
	b, err = s.orch.CheckRights(r.Context(), b, at)
	if err != nil {
		writeError(w, &apiError{http.StatusBadGateway, err})
		return
	}
	tok, err := s.seal.seal(sealBeneficiary, b)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sealed[domain.Beneficiary]{b, tok})
}

// POST /api/evaluate : violations, consignes et facture calculée (indicatif)
func (s *Server) evaluate(w http.ResponseWriter, r *http.Request) {
	in, err := s.evaluationInput(r)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.orch.Evaluate(in))
}

// POST /api/submit : réévalue avec autorité puis facture
func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	in, err := s.evaluationInput(r)
	if err != nil {
		writeError(w, err)
		return
	}
	receipt, err := s.orch.Submit(r.Context(), in)
	switch {
	case errors.Is(err, orchestrator.ErrBlocking):
		writeError(w, &apiError{http.StatusUnprocessableEntity, err})
	case err != nil:
		writeError(w, &apiError{http.StatusBadGateway, err})
	default:
		writeJSON(w, http.StatusOK, receipt)
	}
}

// Construit l'entrée d'évaluation : praticien et bénéficiaire viennent
// uniquement des jetons, le paramétrage du poste du serveur
func (s *Server) evaluationInput(r *http.Request) (domain.EvaluationInput, error) {
	var req invoiceRequest
	if err := decodeJSON(r, &req); err != nil {
		return domain.EvaluationInput{}, err
	}
	in := domain.EvaluationInput{Settings: s.orch.Settings, ThirdParty: req.ThirdParty}
	if err := s.seal.open(sealPractitioner, req.Practitioner, &in.Practitioner); err != nil {
		return in, &apiError{http.StatusForbidden, err}
	}
	if err := s.seal.open(sealBeneficiary, req.Beneficiary, &in.Beneficiary); err != nil {
		return in, &apiError{http.StatusForbidden, err}
	}
	refDate, err := parseDate(req.Date, s.seal.now())
	if err != nil {
		return in, badRequest(err)
	}
	in.RefDate = refDate
	for _, a := range req.Acts {
		act, err := a.toDomain(refDate)
		if err != nil {
			return in, badRequest(err)
		}
		in.Acts = append(in.Acts, act)
	}
	return in, nil
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return badRequest(err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Erreur JSON ; une erreur non typée est une erreur interne
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var ae *apiError
	if errors.As(err, &ae) {
		status = ae.status
	}
	writeJSON(w, status, errorResponse{Error: err.Error()})
}
