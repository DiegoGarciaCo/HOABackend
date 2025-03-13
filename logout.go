package main

import (
	"encoding/json"
	"net/http"
)

func (cfg *apiCfg) logout(w http.ResponseWriter, req *http.Request) {
	type reqParams struct {
		RefreshToken string `json:"refreshToken"`
	}

	var reqBody reqParams
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&reqBody)
	if err != nil {
		http.Error(w, "Could not decode request", http.StatusInternalServerError)
		return
	}

	if reqBody.RefreshToken == "" {
		http.Error(w, "Refresh token is required", http.StatusBadRequest)
		return
	}

	err = cfg.db.InvalidateRefreshToken(req.Context(), reqBody.RefreshToken)
	if err != nil {
		http.Error(w, "Could not invalidate refresh token", http.StatusInternalServerError)
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
