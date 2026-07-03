package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Article struct {
	ID   int     `json:"id"`
	Nom  string  `json:"nom"`
	Prix float64 `json:"prix"`
}

type Panier struct {
	ID       int       `json:"id"`
	Statut   string    `json:"statut"`
	Articles []Article `json:"articles"`
}

var paniers = []Panier{
	{
		ID: 1, Statut: "ouvert",
		Articles: []Article{
			{ID: 1, Nom: "T-shirt", Prix: 25},
			{ID: 2, Nom: "Pantalon", Prix: 45},
		},
	},
	{
		ID: 2, Statut: "validé",
		Articles: []Article{
			{ID: 3, Nom: "Veste", Prix: 80},
		},
	},
}

func prochainIDArticle() int {
	max := 0
	for _, p := range paniers {
		for _, a := range p.Articles {
			if a.ID > max {
				max = a.ID
			}
		}
	}
	return max + 1
}

func assignerIDsArticles(articles []Article) []Article {
	nextID := prochainIDArticle()
	for i := range articles {
		if articles[i].ID == 0 {
			articles[i].ID = nextID
			nextID++
		}
	}
	return articles
}

func validerPanier(p *Panier) string {
	if p.Statut == "" {
		return "le statut est obligatoire"
	}
	for _, a := range p.Articles {
		if a.Nom == "" {
			return "le nom de l'article est obligatoire"
		}
		if a.Prix < 0 {
			return "le prix doit être positif ou nul"
		}
	}
	return ""
}

func getPaniers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(paniers)
}

func getTotalPrix(w http.ResponseWriter, r *http.Request) {
	var total float64
	for _, p := range paniers {
		for _, a := range p.Articles {
			total += a.Prix
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{"total": total})
}

func getPanierByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}
	for _, p := range paniers {
		if p.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"erreur": "panier introuvable"})
}

func supprimerPanier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}
	for i, p := range paniers {
		if p.ID == id {
			paniers = append(paniers[:i], paniers[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"erreur": "panier introuvable"})
}

func mettreAJourPanier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}
	var modif Panier
	err = json.NewDecoder(r.Body).Decode(&modif)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}
	if msg := validerPanier(&modif); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	modif.Articles = assignerIDsArticles(modif.Articles)
	for i, p := range paniers {
		if p.ID == id {
			modif.ID = id
			paniers[i] = modif
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(modif)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"erreur": "panier introuvable"})
}

func ajouterPanier(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	var nouveau Panier
	err := json.NewDecoder(r.Body).Decode(&nouveau)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}
	if msg := validerPanier(&nouveau); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	nouveau.ID = len(paniers) + 1
	nouveau.Articles = assignerIDsArticles(nouveau.Articles)
	paniers = append(paniers, nouveau)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nouveau)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /paniers", getPaniers)
	mux.HandleFunc("POST /paniers/ajouter", ajouterPanier)
	mux.HandleFunc("GET /paniers/total-prix", getTotalPrix)
	mux.HandleFunc("GET /paniers/{id}", getPanierByID)
	mux.HandleFunc("PUT /paniers/{id}", mettreAJourPanier)
	mux.HandleFunc("DELETE /paniers/{id}", supprimerPanier)
	http.ListenAndServe(":8080", mux)
}
