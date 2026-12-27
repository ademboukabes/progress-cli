package i18n

// french maps each English message to its French translation.
var french = map[string]string{
	// Menu
	"Exam grades":                    "Notes d'examens",
	"Continuous assessment":          "Contrôle continu",
	"Semester transcript":            "Relevé de notes semestriel",
	"Annual summary & jury decision": "Bilan annuel & décision du jury",
	"Profile":                        "Profil & informations",
	"Section & group":                "Section & groupe",
	"SETRAM card (tram)":             "Carte SETRAM (tramway)",
	"Switch academic year":           "Changer d'année universitaire",
	"Log out":                        "Se déconnecter",
	"Year %d/%d: %s — %s":            "Année %d/%d : %s — %s",
	"Student":                        "Étudiant",

	// Login
	"Your PROGRES student portal, in the terminal": "Ton espace PROGRES, dans le terminal",
	"Student ID":                "Matricule",
	"Password":                  "Mot de passe",
	"Log in":                    "Se connecter",
	"Please fill in all fields": "Veuillez remplir tous les champs",

	// Help bar
	"next field":            "champ suivant",
	"submit":                "valider",
	"quit":                  "quitter",
	"navigate":              "naviguer",
	"select":                "sélectionner",
	"scroll":                "défiler",
	"page":                  "page",
	"back":                  "retour",
	"b / Esc":               "b / Échap",
	"  %d%%  j/k to scroll": "  %d%%  j/k pour défiler",

	// Loading
	"Restoring your session...":        "Restauration de la session...",
	"Loading your profile...":          "Chargement du profil...",
	"Logging in...":                    "Authentification en cours...",
	"Loading exam grades...":           "Chargement des notes d'examens...",
	"Loading continuous assessment...": "Chargement du contrôle continu...",
	"Loading transcript...":            "Chargement du relevé de notes...",
	"Loading annual summary...":        "Chargement du bilan annuel...",
	"Loading groups...":                "Chargement des groupes...",
	"Loading SETRAM card...":           "Chargement de la carte SETRAM...",

	// Errors
	"Something went wrong":                             "Une erreur est survenue",
	"Press Enter or Esc to go back":                    "Appuyez sur Entrée ou Échap pour revenir",
	"no university enrollment found for this account":  "aucune inscription universitaire trouvée pour ce compte",
	"UUID not found in the token, please log in again": "UUID introuvable dans le token, veuillez vous reconnecter",
	"loading enrollments: %w":                          "chargement des inscriptions : %w",
	"session expired, please log in again":             "session expirée, veuillez vous reconnecter",
	"cannot connect: %w":                               "connexion impossible : %w",
	"wrong student ID or password":                     "identifiants incorrects",
	"server error (%d)":                                "erreur serveur (%d)",
	"invalid response: %w":                             "réponse invalide : %w",
	"empty token received":                             "token vide reçu",
	"request failed: %w":                               "requête échouée : %w",
	"resource not found":                               "ressource introuvable",
	"API error (%d)":                                   "erreur API (%d)",
	"reading response: %w":                             "lecture de la réponse : %w",

	// Grades
	"Subject":                              "Matière",
	"Coef":                                 "Coeff",
	"Session":                              "Session",
	"Grade":                                "Note",
	"Status":                               "Statut",
	"Session 1":                            "Session 1",
	"Make-up":                              "Rattrapage",
	"Absent / not entered":                 "Absent / non saisi",
	"No grades available for this period.": "Aucune note disponible pour cette période.",
	"CC grade":                             "Note CC",
	"No continuous assessment grades available.": "Aucune note de contrôle continu disponible.",

	// Transcript
	"Transcript & annual summary":            "Relevé de notes & bilan annuel",
	"Credits earned: %.0f":                   "Crédits acquis : %.0f",
	"Credits":                                "Crédits",
	"Average":                                "Moyenne",
	"No transcript available for this year.": "Aucun relevé disponible pour cette année.",
	"Annual summary":                         "Bilan annuel",
	"Overall average":                        "Moyenne générale",
	"Credits earned":                         "Crédits acquis",
	"Jury decision":                          "Décision du jury",

	// Profile
	"Civil identity":         "Identité civile",
	"Last name":              "Nom",
	"First name":             "Prénom",
	"Last name (Arabic)":     "Nom (arabe)",
	"First name (Arabic)":    "Prénom (arabe)",
	"Date of birth":          "Date de naissance",
	"Place of birth":         "Lieu de naissance",
	"Social security no.":    "NSS",
	"University enrollments": "Inscriptions universitaires",

	// Groups
	"No group information available.": "Aucune information de groupe disponible.",
	"Section":                         "Section",
	"Tutorial group":                  "Groupe TD/TP",

	// SETRAM
	"SETRAM card": "Carte SETRAM",
	"No SETRAM card available for this year.": "Aucune carte SETRAM disponible pour cette année.",
	"Transport request":                       "Demande de transport",
	"Date":                                    "Date",
	"Paid":                                    "Payé",
	"yes":                                     "oui",
	"no":                                      "non",
	"Expires":                                 "Expire le",
	"Cannot display the QR code.":             "QR code impossible à afficher.",
	"Window too narrow for the QR code, make it wider.": "Fenêtre trop étroite pour le QR code, agrandissez-la.",
	"Make the window taller to see the whole QR code.":  "Agrandissez la fenêtre pour voir le QR code en entier.",
}
