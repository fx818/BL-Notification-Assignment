package models

type BuyLead struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PostedBy    string  `json:"postedby"`
	Quantity    int     `json:"quantity"`
	Budget      float64 `json:"budget"`
	Location    string  `json:"location"`
	Category    string  `json:"category"`
	Distance    float64 `json:"distance"`
	Retail      bool    `json:"retail"`
}
