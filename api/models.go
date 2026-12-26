package api

type JoinResponse struct {
	Token           string   `json:"token"`
	Address         string   `json:"address"`
	Port            int      `json:"port"`
	PublicKey       string   `json:"public_key"`
	ChatDisable     bool     `json:"chat_disable"`
	PlayTimeWarning bool     `json:"play_time_warning"`
	AgeRating       string   `json:"age_rating"`
	ContentWarnings []string `json:"content_warnings"`
	PurchaseToken   string   `json:"purchase_token"`
}

type RefreshResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}
