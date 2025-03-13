package main

import (
	"log"
	"net/http"
)

func (cfg *apiCfg) getContent(w http.ResponseWriter, req *http.Request) {
	type ResBody struct {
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

	data, err := cfg.db.GetHomePageContent(req.Context(), 1)
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Print("Successfully sent content")

	respondWithJSON(w, http.StatusOK, ResBody{
		Hero: struct {
			Heading1   string `json:"heading1"`
			Paragraph1 string `json:"paragraph1"`
			Button1    string `json:"button1"`
			Button2    string `json:"button2"`
		}{
			Heading1:   data.HeroHeading1,
			Paragraph1: data.HeroParagraph1,
			Button1:    data.HeroButton1,
			Button2:    data.HeroButton2,
		},
		Content: struct {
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
		}{
			Heading2:         data.ContentHeading2,
			Paragraph2:       data.ContentParagraph2,
			Paragraph3:       data.ContentParagraph3,
			Paragraph4:       data.ContentParagraph4,
			Heading3:         data.ContentHeading3,
			Paragraph5:       data.ContentParagraph5,
			Paragraph6:       data.ContentParagraph6,
			Heading4:         data.ContentHeading4,
			Paragraph7:       data.ContentParagraph7,
			Paragraph8:       data.ContentParagraph8,
			Announcements:    data.ContentAnnouncements,
			FooterHeading1:   data.FooterHeading1,
			FooterHeading2:   data.FooterHeading2,
			FooterParagraph1: data.FooterParagraph1,
			FooterParagraph2: data.FooterParagraph2,
		},
	})
}
