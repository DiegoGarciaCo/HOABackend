package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/DiegoGarciaCo/homeOwnersApi/internal/auth"
	"github.com/DiegoGarciaCo/homeOwnersApi/internal/database"
)

func (cfg *apiCfg) updateContent(w http.ResponseWriter, req *http.Request) {
	type RequestBody struct {
		Hero struct {
			Heading1   string `json:"heading1"`
			Paragraph1 string `json:"paragraph1"`
			Button1    string `json:"button1"`
			Button2    string `json:"button2"`
		} `json:"hero"`
		Content struct {
			Heading2         string `json:"heading2"`
			Paragraph2       string `json:"paragraph2"`
			Paragraph3       string `json:"paragraph3"`
			Paragraph4       string `json:"paragraph4"`
			Heading3         string `json:"heading3"`
			Paragraph5       string `json:"paragraph5"`
			Paragraph6       string `json:"paragraph6"`
			Heading4         string `json:"heading4"`
			Paragraph7       string `json:"paragraph7"`
			Paragraph8       string `json:"paragraph8"`
			Announcements    string `json:"announcements"`
			FooterHeading1   string `json:"footerHeading1"`
			FooterHeading2   string `json:"footerHeading2"`
			FooterParagraph1 string `json:"footerParagraph1"`
			FooterParagraph2 string `json:"footerParagraph2"`
		} `json:"content"`
	}

	tokenString, err := auth.GetBearerToken(req.Header)
	if err != nil {
		log.Print("Malformed Header")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID, err := auth.ValidateJWT(tokenString, cfg.secret)
	if err != nil {
		log.Print("Invalid JWT")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	_, err = cfg.db.GetUserByID(req.Context(), userID)
	if err != nil {
		log.Print("Invalid User")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	data := RequestBody{}
	decoder := json.NewDecoder(req.Body)
	err = decoder.Decode(&data)
	if err != nil {
		log.Print("Could not decode")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	homeData, err := cfg.db.UpdateHomePageContent(req.Context(), database.UpdateHomePageContentParams{
		ID:                   1,
		HeroHeading1:         data.Hero.Heading1,
		HeroParagraph1:       data.Hero.Paragraph1,
		HeroButton1:          data.Hero.Button1,
		HeroButton2:          data.Hero.Button2,
		ContentHeading2:      data.Content.Heading2,
		ContentParagraph2:    data.Content.Paragraph2,
		ContentParagraph3:    data.Content.Paragraph3,
		ContentParagraph4:    data.Content.Paragraph4,
		ContentHeading3:      data.Content.Heading3,
		ContentParagraph5:    data.Content.Paragraph5,
		ContentParagraph6:    data.Content.Paragraph6,
		ContentHeading4:      data.Content.Heading4,
		ContentParagraph7:    data.Content.Paragraph7,
		ContentParagraph8:    data.Content.Paragraph8,
		ContentAnnouncements: data.Content.Announcements,
		FooterHeading1:       data.Content.FooterHeading1,
		FooterHeading2:       data.Content.FooterHeading2,
		FooterParagraph1:     data.Content.FooterParagraph1,
		FooterParagraph2:     data.Content.FooterParagraph2,
	})
	if err != nil {
		log.Print("Could not update")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Print("Update Successful")
	respondWithJSON(w, http.StatusOK, homeData)
}
