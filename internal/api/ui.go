package api

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"vitaleng/internal/domain"
	"vitaleng/web"
)

// Principe des échanges HTMX :
//   - <body hx-target="#modal"> : toute réponse va par défaut dans la sous-fenêtre ;
//   - une réponse vide ferme la sous-fenêtre, une réponse non vide l'ouvre (app.js) ;
//   - les zones de l'écran (CPS, Vitale, grille, pied) sont renvoyées en
//     hx-swap-oob après chaque action qui modifie l'état.

// Interface HTMX : renvoie du HTML, jamais du JSON
type ui struct {
	tpl   *template.Template
	s     *stubSession
	token string
}

func newUI(token string) *ui {
	tpl := template.Must(template.New("").Funcs(template.FuncMap{
		"euros": func(c domain.Cents) string { return c.String() },
		"date":  func(t time.Time) string { return t.Format("02/01/2006") },
		"masque": func(anonyme bool, s string) string {
			if anonyme {
				return strings.Repeat("*", len([]rune(s)))
			}
			return s
		},
		"plus1": func(i int) int { return i + 1 },
		"list":  func(v ...string) []string { return v },
	}).ParseFS(web.Templates, "templates/*.html"))
	return &ui{tpl: tpl, s: newStubSession(), token: token}
}

// Routes des fragments HTMX, toutes sous /ui/
func (a *ui) routes(mux *http.ServeMux) {
	// cartes
	mux.HandleFunc("POST /ui/cps", a.lireCPS)
	mux.HandleFunc("GET /ui/cps/situation", a.formSituation)
	mux.HandleFunc("POST /ui/cps/situation", a.choisirSituation)
	mux.HandleFunc("POST /ui/vitale", a.lireVitale)
	mux.HandleFunc("GET /ui/vitale/beneficiaire", a.formBeneficiaire)
	mux.HandleFunc("POST /ui/vitale/beneficiaire", a.choisirBeneficiaire)
	mux.HandleFunc("POST /ui/adri", a.adri)

	// actes
	mux.HandleFunc("GET /ui/actes/nouveau", a.formActe)
	mux.HandleFunc("GET /ui/actes/{i}", a.formActe)
	mux.HandleFunc("POST /ui/actes/apercu", a.apercuActe)
	mux.HandleFunc("POST /ui/actes", a.enregistrerActe)
	mux.HandleFunc("POST /ui/actes/{i}", a.enregistrerActe)
	mux.HandleFunc("DELETE /ui/actes/{i}", a.supprimerActe)

	// sous-fenêtres diverses
	mux.HandleFunc("GET /ui/amc", a.formAMC)
	mux.HandleFunc("POST /ui/amc", a.enregistrerAMC)
	mux.HandleFunc("GET /ui/config", a.formConfig)
	mux.HandleFunc("POST /ui/config", a.enregistrerConfig)
	mux.HandleFunc("GET /ui/historique", a.historique)
	mux.HandleFunc("GET /ui/quittance", a.quittance)
	mux.HandleFunc("GET /ui/assist-amc", a.nonDisponible)
	mux.HandleFunc("GET /ui/menu/{nom}", a.nonDisponible)

	// facture
	mux.HandleFunc("POST /ui/anonyme", a.anonyme)
	mux.HandleFunc("POST /ui/effacer", a.effacer)
	mux.HandleFunc("POST /ui/fse", a.fse)
}

// ---- rendu ----

// Données des zones de l'écran
type vue struct {
	Token string
	S     *stubSession
	Sit   *Situation
	Ben   *Beneficiaire
	OOB   bool
	Jour  time.Time
}

func (a *ui) vue(oob bool) vue {
	v := vue{Token: a.token, S: a.s, OOB: oob, Jour: time.Now()}
	if a.s.Situation >= 0 {
		v.Sit = &a.s.Situations[a.s.Situation]
	}
	if a.s.Beneficiaire >= 0 {
		v.Ben = &a.s.Beneficiaires[a.s.Beneficiaire]
	}
	return v
}

// Écrit le contenu de la sous-fenêtre (vide = fermeture) puis les zones à jour
func (a *ui) repondre(w http.ResponseWriter, modal string, data any) {
	var buf bytes.Buffer
	if modal != "" {
		if err := a.tpl.ExecuteTemplate(&buf, modal, data); err != nil {
			a.erreur(w, err)
			return
		}
	}
	if err := a.tpl.ExecuteTemplate(&buf, "zones", a.vue(true)); err != nil {
		a.erreur(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

// Sous-fenêtre seule, sans toucher à l'écran
func (a *ui) modal(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := a.tpl.ExecuteTemplate(&buf, name, data); err != nil {
		a.erreur(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func (a *ui) erreur(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

// Message simple dans la sous-fenêtre
func (a *ui) message(w http.ResponseWriter, titre string, lignes ...string) {
	a.repondre(w, "modal-message", map[string]any{"Titre": titre, "Lignes": lignes})
}

func (a *ui) lock() func() {
	a.s.mu.Lock()
	return a.s.mu.Unlock
}

// ---- page ----

func (a *ui) page(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if err := a.tpl.ExecuteTemplate(w, "page", a.vue(false)); err != nil {
		a.erreur(w, err)
	}
}

// ---- cartes ----

func (a *ui) lireCPS(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.s.Situations = fakeCPS()
	if len(a.s.Situations) == 1 {
		a.s.Situation = 0
		a.repondre(w, "", nil)
		return
	}
	a.repondre(w, "modal-situation", a.s)
}

func (a *ui) formSituation(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if len(a.s.Situations) == 0 {
		a.message(w, "CPS", "Insérez la carte CPS puis cliquez sur CPS.")
		return
	}
	a.modal(w, "modal-situation", a.s)
}

func (a *ui) choisirSituation(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if i, err := strconv.Atoi(r.FormValue("i")); err == nil && i >= 0 && i < len(a.s.Situations) {
		a.s.Situation = i
	}
	a.repondre(w, "", nil)
}

func (a *ui) lireVitale(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.s.Beneficiaires = fakeVitale()
	a.s.Beneficiaire = -1
	a.s.DroitsADRi = false
	a.repondre(w, "modal-beneficiaire", a.s)
}

func (a *ui) formBeneficiaire(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if len(a.s.Beneficiaires) == 0 {
		a.message(w, "Vitale", "Insérez la carte Vitale puis cliquez sur Vitale.")
		return
	}
	a.modal(w, "modal-beneficiaire", a.s)
}

func (a *ui) choisirBeneficiaire(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if i, err := strconv.Atoi(r.FormValue("i")); err == nil && i >= 0 && i < len(a.s.Beneficiaires) {
		a.s.Beneficiaire = i
		a.s.DroitsADRi = false
	}
	a.repondre(w, "", nil)
}

func (a *ui) adri(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if a.s.Beneficiaire < 0 {
		a.message(w, "ADRi", "Sélectionnez d'abord un bénéficiaire.")
		return
	}
	time.Sleep(600 * time.Millisecond) // simule l'appel au téléservice
	a.s.DroitsADRi = true
	a.repondre(w, "", nil)
}

// ---- actes ----

type formActe struct {
	Index  int // -1 = nouvel acte
	Date   string
	Saisie string
	ALD    bool
	Qualif string
	Erreur string
}

func (a *ui) formActe(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if a.s.Securisee {
		a.message(w, "Saisie", "Facture déjà sécurisée : cliquez sur [Eff.] pour une nouvelle facture.")
		return
	}
	f := formActe{Index: -1, Date: time.Now().Format("2006-01-02")}
	if v := r.PathValue("i"); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil || i < 0 || i >= len(a.s.Actes) {
			http.NotFound(w, r)
			return
		}
		ac := a.s.Actes[i]
		f = formActe{Index: i, Date: ac.Date.Format("2006-01-02"), Saisie: ac.Saisie,
			ALD: ac.ALD, Qualif: ac.Qualif}
	}
	a.modal(w, "modal-acte", f)
}

// Consigne en temps réel pendant la frappe
func (a *ui) apercuActe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	saisie := r.FormValue("saisie")
	if saisie == "" {
		return
	}
	lib, h, err := evaluerActe(saisie)
	if err != nil {
		template.HTMLEscape(w, []byte("⚠ "+err.Error()))
		return
	}
	template.HTMLEscape(w, []byte(lib+" : "+h.String()+" €"))
}

func (a *ui) enregistrerActe(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	f := formActe{Index: -1, Date: r.FormValue("date"), Saisie: r.FormValue("saisie"),
		ALD: r.FormValue("ald") != "", Qualif: r.FormValue("qualif")}
	if v := r.PathValue("i"); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil || i < 0 || i >= len(a.s.Actes) {
			http.NotFound(w, r)
			return
		}
		f.Index = i
	}

	d, err := time.Parse("2006-01-02", f.Date)
	if err != nil {
		f.Erreur = "Date invalide"
		a.modal(w, "modal-acte", f)
		return
	}
	lib, h, err := evaluerActe(f.Saisie)
	if err != nil {
		f.Erreur = err.Error()
		a.modal(w, "modal-acte", f)
		return
	}

	ac := Acte{Date: d, Saisie: f.Saisie, Libelle: lib, ALD: f.ALD, Qualif: f.Qualif, Honoraire: h}
	if f.Index >= 0 {
		a.s.Actes[f.Index] = ac
	} else {
		a.s.Actes = append(a.s.Actes, ac)
	}
	a.repondre(w, "", nil)
}

func (a *ui) supprimerActe(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	i, err := strconv.Atoi(r.PathValue("i"))
	if err != nil || i < 0 || i >= len(a.s.Actes) {
		http.NotFound(w, r)
		return
	}
	a.s.Actes = append(a.s.Actes[:i], a.s.Actes[i+1:]...)
	a.repondre(w, "", nil)
}

// ---- mutuelle (AMC) ----

func (a *ui) formAMC(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if a.s.Beneficiaire < 0 {
		a.message(w, "Support AMC", "Sélectionnez d'abord un bénéficiaire.")
		return
	}
	b := a.s.Beneficiaires[a.s.Beneficiaire]
	m := AMC{}
	if b.Mutuelle != nil {
		m = *b.Mutuelle
	}
	a.modal(w, "modal-amc", map[string]any{"Ben": b, "AMC": m})
}

func (a *ui) enregistrerAMC(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if a.s.Beneficiaire < 0 {
		a.repondre(w, "", nil)
		return
	}
	b := &a.s.Beneficiaires[a.s.Beneficiaire]
	if r.FormValue("aucune") != "" || r.FormValue("numero") == "" {
		b.Mutuelle = nil
	} else {
		b.Mutuelle = &AMC{
			Numero: r.FormValue("numero"), Nom: r.FormValue("nom"), Contrat: r.FormValue("contrat"),
			Debut: r.FormValue("debut"), Fin: r.FormValue("fin"), TiersPayant: r.FormValue("tp") != "",
		}
	}
	a.repondre(w, "", nil)
}

// ---- paramètres, historique ----

func (a *ui) formConfig(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.modal(w, "modal-config", a.s.Config)
}

func (a *ui) enregistrerConfig(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.s.Config = posteConfig{Lieu: r.FormValue("lieu"), Zone: r.FormValue("zone"), TPDefaut: r.FormValue("tp") != ""}
	a.repondre(w, "", nil)
}

func (a *ui) historique(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.modal(w, "modal-historique", a.s.Historique)
}

func (a *ui) quittance(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if len(a.s.Historique) == 0 {
		a.message(w, "Quittance", "Aucune facture sécurisée dans cette session.")
		return
	}
	a.modal(w, "modal-quittance", a.s.Historique[0])
}

func (a *ui) nonDisponible(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	nom := r.PathValue("nom")
	if nom == "" {
		nom = "Assistant AMC"
	}
	a.message(w, nom, "Fonction non disponible dans la maquette.")
}

// ---- facture ----

func (a *ui) anonyme(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.s.Anonyme = !a.s.Anonyme
	a.repondre(w, "", nil)
}

func (a *ui) effacer(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	a.s.Effacer()
	a.repondre(w, "", nil)
}

func (a *ui) fse(w http.ResponseWriter, r *http.Request) {
	defer a.lock()()
	if a.s.Securisee {
		a.modal(w, "modal-quittance", a.s.Historique[0])
		return
	}
	if v := a.s.Bloquants(); len(v) > 0 {
		a.message(w, "Facturation refusée", v...)
		return
	}
	time.Sleep(800 * time.Millisecond) // simule formatage + sécurisation
	q := a.s.Securiser(time.Now())
	a.repondre(w, "modal-quittance", q)
}
