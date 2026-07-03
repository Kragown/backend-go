package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPaniersInitiaux(t *testing.T) {
	if len(paniers) < 2 {
		t.Errorf("attendu au moins 2 paniers, obtenu %d", len(paniers))
	}
}

func TestGetPaniers(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/paniers", nil)
	w := httptest.NewRecorder()

	getPaniers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("attendu 200, obtenu %d", w.Code)
	}
}

func TestAjouterPanierValide(t *testing.T) {
	body := strings.NewReader(`{"statut":"ouvert","articles":[{"nom":"Chaussures","prix":60}]}`)
	req := httptest.NewRequest(http.MethodPost, "/paniers/ajouter", body)
	w := httptest.NewRecorder()

	ajouterPanier(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("attendu 201, obtenu %d", w.Code)
	}
}

func TestAjouterPanierStatutVide(t *testing.T) {
	body := strings.NewReader(`{"statut":"","articles":[{"nom":"T-shirt","prix":25}]}`)
	req := httptest.NewRequest(http.MethodPost, "/paniers/ajouter", body)
	w := httptest.NewRecorder()

	ajouterPanier(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("attendu 400, obtenu %d", w.Code)
	}
}

func TestSupprimerPanierInexistant(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/paniers/999", nil)
	req.SetPathValue("id", "999")
	w := httptest.NewRecorder()

	supprimerPanier(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("attendu 404, obtenu %d", w.Code)
	}
}
