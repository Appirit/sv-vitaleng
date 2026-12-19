package domain

import "time"

// Acte saisi (NGAP ou CCAM) ; montants en centimes, jamais de float
type Act struct {
	Code        string // code NGAP, ou code CCAM pour un acte CCAM
	Date        time.Time
	Quantity    int
	Coef        Coef // coefficient x100 (1,5 -> 150)
	Modifiers   []string
	Fee         Cents
	Exoneration string

	CCAM          bool   // acte CCAM (Code porte alors le code CCAM)
	ActivityPhase string // CCAM : complément activité/phase
	Supplement    string // CCAM : code supplémentaire (association, remboursement exceptionnel...)
	LPPCode       string // code LPP ou NABM
	UnitPrice     Cents  // prix unitaire public (LPP)
	Sessions      int    // dénombrement, nombre de séances

	ExpenseQualifier string // qualificatif de la dépense (D, E, F, G, N, A, B, L)
	MultipleAct      string // indicateur d'actes multiples ("0", "1" = /2, "2" = gratuit)
	AtHome           bool   // exécuté à domicile
	Night            bool   // NGAP : nuit
	SundayHoliday    bool   // NGAP : dimanche ou jour férié
	Emergency        bool   // urgence
	ALD              bool   // en rapport avec une affection longue durée
	Teeth            []int  // numéros normalisés de dents (dentaire)

	PriorAgreement     bool      // soumis à entente préalable
	PriorAgreementCode string    // code accord entente préalable
	PriorAgreementDate time.Time // date d'envoi de la demande
}
