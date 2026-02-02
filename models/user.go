package models

type UserData struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Age      int     `json:"age"`
	Location string  `json:"location"`
	Distance float64 `json:"distance"`
	Category string  `json:"category"`
	Retail   bool    `json:"retail"`
}
