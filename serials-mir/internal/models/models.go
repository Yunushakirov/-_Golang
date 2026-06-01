package models

type Content struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	ImageURL    string `json:"imageUrl"`
	HeroImage   string `json:"heroImage,omitempty"`
	Description string `json:"description"`
	Rating      string `json:"rating"`
	Year        string `json:"year"`
}
