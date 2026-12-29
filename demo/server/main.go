// Command server is a fake PROGRES API with fictional data, used to record
// the README demo without a real student account.
//
//	go run ./demo/server            # listens on 127.0.0.1:8765
package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

const uuid = "00000000-0000-4000-8000-000000000001"

func f(v float64) *float64 { return &v }

func token() string {
	enc := base64.RawURLEncoding.EncodeToString
	header := enc([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := enc([]byte(`{"uuid":"` + uuid + `","exp":4102444800}`))
	return header + "." + payload + ".demo"
}

var individu = map[string]any{
	"id": 1, "nomLatin": "BENALI", "prenomLatin": "Yacine",
	"nomArabe": "بن علي", "prenomArabe": "ياسين",
	"dateNaissance": "2004-03-14", "lieuNaissance": "Alger",
}

func dia(id int, year, code, level string) map[string]any {
	return map[string]any{
		"id": id, "anneeAcademiqueCode": year, "codeNiveau": code,
		"niveauLibelleLongLt": level, "niveauId": id, "ofLlFiliere": "Informatique",
		"ofLlSpecialite": "Informatique", "ouvertureOffreFormationId": id,
		"llEtablissementLatin": "Université des Sciences et de la Technologie Houari Boumediene",
		"numeroInscription":    "DEMO", "refLibelleCycle": "Licence",
		"individuNomLatin": "BENALI", "individuPrenomLatin": "Yacine",
	}
}

var dias = []any{
	dia(102, "2025/2026", "L3", "Licence 3 Informatique"),
	dia(101, "2024/2025", "L2", "Licence 2 Informatique"),
}

func note(m string, n *float64, coef float64, session string) map[string]any {
	return map[string]any{"mcLibelleFr": m, "noteExamen": n, "rattachementMcCoefficient": coef,
		"planningSessionIntitule": session, "dateLimiteDepotRecours": "2026-01-29"}
}

var notes = []any{
	note("Théorie des graphes", f(16), 3, "session_1"),
	note("Algorithmique et complexité", f(14.5), 4, "session_1"),
	note("Programmation orientée objet", f(12.25), 4, "session_1"),
	note("Bases de données", f(10.75), 3, "session_1"),
	note("Réseaux informatiques", f(8.5), 3, "session_1"),
	note("Génie logiciel", f(13), 2, "session_1"),
	note("Anglais scientifique", f(15.5), 1, "session_1"),
	note("Réseaux informatiques", f(11.25), 3, "rattrappage"),
}

var notesCC = []any{
	map[string]any{"mcLibelleFr": "Théorie des graphes", "noteCC": 15, "coefficient": 3},
	map[string]any{"mcLibelleFr": "Algorithmique et complexité", "noteCC": 13.5, "coefficient": 4},
	map[string]any{"mcLibelleFr": "Programmation orientée objet", "noteCC": 16, "coefficient": 4},
	map[string]any{"mcLibelleFr": "Bases de données", "noteCC": 12, "coefficient": 3},
	map[string]any{"mcLibelleFr": "Réseaux informatiques", "noteCC": 11, "coefficient": 3},
}

func mc(name string, moy, coef, cr float64) map[string]any {
	return map[string]any{"mcLibelleFr": name, "moyenneGenerale": moy, "coefficient": coef, "creditObtenu": cr}
}

var bilans = []any{
	map[string]any{
		"id": 1, "periodeLibelleFr": "Semestre 5", "niveauLibelleLongLt": "Licence 3 Informatique",
		"moyenne": 12.48, "moyenneSemestre": 12.48, "creditAcquis": 30,
		"bilanUes": []any{
			map[string]any{"ueLibelleFr": "UE Fondamentale 1", "ueNatureLcFr": "Fondamentale", "moyenne": 13.37,
				"credit": 12, "creditAcquis": 12, "bilanMcs": []any{
					mc("Algorithmique et complexité", 14.5, 4, 6), mc("Programmation orientée objet", 12.25, 4, 6)}},
			map[string]any{"ueLibelleFr": "UE Fondamentale 2", "ueNatureLcFr": "Fondamentale", "moyenne": 10.81,
				"credit": 10, "creditAcquis": 10, "bilanMcs": []any{
					mc("Bases de données", 10.75, 3, 5), mc("Réseaux informatiques", 10.87, 3, 5)}},
			map[string]any{"ueLibelleFr": "UE Méthodologique", "ueNatureLcFr": "Méthodologique", "moyenne": 13.67,
				"credit": 6, "creditAcquis": 6, "bilanMcs": []any{
					mc("Théorie des graphes", 16, 3, 4), mc("Génie logiciel", 13, 2, 2)}},
			map[string]any{"ueLibelleFr": "UE Transversale", "ueNatureLcFr": "Transversale", "moyenne": 15.5,
				"credit": 2, "creditAcquis": 2, "bilanMcs": []any{mc("Anglais scientifique", 15.5, 1, 2)}},
		},
	},
}

var annuel = []any{map[string]any{"moyenne": 12.48, "creditAcquis": 60,
	"typeDecisionLibelleFr": "Admis(e)", "typeDecisionLibelleAr": "ناجح(ة)"}}

var groups = []any{
	map[string]any{"nomSection": "Section A", "nomGroupePedagogique": "Groupe 2", "periodeLibelleLongLt": "Semestre 5"},
	map[string]any{"nomSection": "Section A", "nomGroupePedagogique": "Groupe 2", "periodeLibelleLongLt": "Semestre 6"},
}

var setram = map[string]any{"qrCodeCardSetram": "DEMO-PROGRESS-CLI-NOT-A-REAL-CARD",
	"dateExpirationCardSetram": "2026-08-31", "dateDemandeTransport": "2025-10-01", "transportPayed": true}

// reply writes v as the JSON response.
func reply(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func main() {
	routes := map[string]any{
		"/individu": individu, "/dias": dias, "/noteExamens": notes, "/notesCC": notesCC,
		"/periode/bilans": bilans, "/annuel/bilan": annuel, "/groups": groups,
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/authentication/v1/" {
			reply(w, map[string]string{"token": token()})
			return
		}
		if strings.Contains(r.URL.Path, "/getCardeTransportSetram/") {
			reply(w, setram)
			return
		}
		// Older year: no data, like a real account.
		if strings.Contains(r.URL.Path, "/101") {
			reply(w, []any{})
			return
		}
		for suffix, body := range routes {
			if strings.HasSuffix(r.URL.Path, suffix) {
				reply(w, body)
				return
			}
		}
		http.NotFound(w, r)
	})
	log.Println("fake PROGRES API on http://127.0.0.1:8765")
	log.Fatal(http.ListenAndServe("127.0.0.1:8765", nil))
}
