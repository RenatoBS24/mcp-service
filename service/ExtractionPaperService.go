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

	result := db.Exec(queryPaper,
		paper.DOIUrl, paper.Title, paper.PublicationYear,
		paper.Citations, paper.PublicationType, paper.ArchitecturalApproach, paper.Suitability)

	if result.Error != nil {
		return result.Error
	}
	var paperID int64
	db.Raw("SELECT LAST_INSERT_ID()").Scan(&paperID)

	queryKeyword := `INSERT INTO paper_keywords (paper_id, keyword) VALUES (?, ?)`

	for _, kw := range paper.Keywords {
		db.Exec(queryKeyword, paperID, kw)
	}
	return nil
}
