package service

import (
	"mcp-service/model"

	"gorm.io/gorm"
)

func SavePaper(db *gorm.DB, paper model.ExtractionPaper) error {
	queryPaper := `
		INSERT INTO papers_extraction 
		(doi_url, title, publication_year, citations, publication_type, architectural_approach, suitability) 
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	result, err := db.Exec(queryPaper,
		paper.DOIUrl, paper.Title, paper.PublicationYear,
		paper.Citations, paper.PublicationType, paper.ArchitecturalApproach, paper.Suitability)

	if err != nil {
		return err
	}
	paperID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	queryKeyword := `INSERT INTO paper_keywords (paper_id, keyword) VALUES (?, ?)`

	for _, kw := range paper.Keywords {
		_, err := db.Exec(queryKeyword, paperID, kw)
		if err != nil {
			continue
		}
	}

	return nil
}
