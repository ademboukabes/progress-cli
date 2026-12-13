package models

import "strings"

// IndividuInfo represents the student's civil identity from /api/infos/bac/{uuid}/individu
type IndividuInfo struct {
	ID            int    `json:"id"`
	NomLatin      string `json:"nomLatin"`
	PrenomLatin   string `json:"prenomLatin"`
	NomArabe      string `json:"nomArabe"`
	PrenomArabe   string `json:"prenomArabe"`
	DateNaissance string `json:"dateNaissance"`
	LieuNaissance string `json:"lieuNaissance"`
	NSS           string `json:"nss"`
}

// Dia represents a university enrollment record from /api/infos/bac/{uuid}/dias
type Dia struct {
	ID                        int    `json:"id"`
	AnneeAcademiqueCode       string `json:"anneeAcademiqueCode"`
	CodeNiveau                string `json:"codeNiveau"`
	NiveauLibelleLongLt       string `json:"niveauLibelleLongLt"`
	NiveauID                  int    `json:"niveauId"`
	OfLlFiliere               string `json:"ofLlFiliere"`
	OfLlSpecialite            string `json:"ofLlSpecialite"`
	OuvertureOffreFormationID int    `json:"ouvertureOffreFormationId"`
	EtablissementID           int    `json:"etablissementId"`
	LlEtablissementLatin      string `json:"llEtablissementLatin"`
	NumeroInscription         string `json:"numeroInscription"`
	RefLibelleCycle           string `json:"refLibelleCycle"`
	IndividuNomLatin          string `json:"individuNomLatin"`
	IndividuPrenomLatin       string `json:"individuPrenomLatin"`
}

// NoteExamen represents a single exam grade from /api/infos/planningSession/dia/{cardId}/noteExamens
type NoteExamen struct {
	LibelleMatiere    string   `json:"mcLibelleFr"`
	Note              *float64 `json:"noteExamen"` // nil when absent / not yet entered
	Coefficient       float64  `json:"rattachementMcCoefficient"`
	SessionIntitule   string   `json:"planningSessionIntitule"` // "session_1" or "rattrappage"
	DateLimiteRecours string   `json:"dateLimiteDepotRecours"`
}

// IsRattrapage reports whether the grade belongs to the make-up session.
func (n NoteExamen) IsRattrapage() bool {
	return strings.Contains(strings.ToLower(n.SessionIntitule), "ratt")
}

// NoteCC represents a continuous assessment grade from /api/infos/controleContinue/dia/{cardId}/notesCC
type NoteCC struct {
	LibelleMatiere string  `json:"mcLibelleFr"`
	NoteCC         float64 `json:"noteCC"`
	Coefficient    float64 `json:"coefficient"`
}

// MatiereBilan holds subject-level details inside a UE bilan (bilanMcs)
type MatiereBilan struct {
	LibelleMatiere  string  `json:"mcLibelleFr"`
	MoyenneGenerale float64 `json:"moyenneGenerale"`
	Coefficient     float64 `json:"coefficient"`
	CreditObtenu    float64 `json:"creditObtenu"`
}

// UEBilan holds UE-level details inside a period bilan
type UEBilan struct {
	LibelleUE    string         `json:"ueLibelleFr"`
	NatureUE     string         `json:"ueNatureLcFr"`
	Moyenne      float64        `json:"moyenne"`
	Credit       float64        `json:"credit"`
	CreditAcquis float64        `json:"creditAcquis"`
	Matieres     []MatiereBilan `json:"bilanMcs"`
}

// PeriodeBilan is a semester summary from /api/infos/bac/{uuid}/dias/{cardId}/periode/bilans
type PeriodeBilan struct {
	ID               int       `json:"id"`
	LibellePeriodeFr string    `json:"periodeLibelleFr"`
	LibellePeriodeAr string    `json:"periodeLibelleAr"`
	NiveauLibelle    string    `json:"niveauLibelleLongLt"`
	Moyenne          float64   `json:"moyenne"`
	MoyenneSemestre  float64   `json:"moyenneSemestre"`
	CreditAcquis     float64   `json:"creditAcquis"`
	UEs              []UEBilan `json:"bilanUes"`
}

// BilanAnnuelEntry is one entry from /api/infos/bac/{uuid}/dia/{cardId}/annuel/bilan
// The endpoint returns an array; we take the last element.
type BilanAnnuelEntry struct {
	Moyenne               float64 `json:"moyenne"`
	CreditAcquis          float64 `json:"creditAcquis"`
	TypeDecisionLibelleFr string  `json:"typeDecisionLibelleFr"`
	TypeDecisionLibelleAr string  `json:"typeDecisionLibelleAr"`
}

// Group represents a student's section/group from /api/infos/dia/{cardId}/groups
type Group struct {
	LibelleSection string `json:"nomSection"`
	LibelleGroupe  string `json:"nomGroupePedagogique"`
	CodePeriode    string `json:"periodeLibelleLongLt"`
}

// SetramCard is the tramway card from /api/infos/getCardeTransportSetram/{uuid}/{cardId}
type SetramCard struct {
	QRCode         string `json:"qrCodeCardSetram"`
	DateExpiration string `json:"dateExpirationCardSetram"`
	DateDemande    string `json:"dateDemandeTransport"`
	Paye           bool   `json:"transportPayed"`
}

// Session holds the runtime state of the authenticated user.
type Session struct {
	Token    string
	UUID     string
	Dias     []Dia
	Individu IndividuInfo
}
