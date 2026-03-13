package order

type Customer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Order struct {
	ID         string   `json:"id"`
	PlatformID string   `json:"platform_id"`
	Customer   Customer `json:"customer"`
}
