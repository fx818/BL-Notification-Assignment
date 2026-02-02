package models

type Notification struct {
	ID       int    `json:"id"`
	Message  string `json:"message"`
	To       string `json:"to"`
	From     string `json:"from"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	SentAt   string `json:"sent_at"`
}
