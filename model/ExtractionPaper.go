package model

type ExtractionPaper struct {
	ID                    int64    `json:"id,omitempty"`
	DOIUrl                string   `json:"doi_url"`
	Title                 string   `json:"title"`
	PublicationYear       int      `json:"publication_year"`
	Citations             int      `json:"citations"`
	PublicationType       string   `json:"publication_type"`
	ArchitecturalApproach string   `json:"architectural_approach"`
	Suitability           string   `json:"suitability"`
	Keywords              []string `json:"keywords"`
}
