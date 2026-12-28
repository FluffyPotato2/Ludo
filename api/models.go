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

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type Place struct {
	Id               uint64   `json:"id"`
	OwnerId          uint64   `json:"owner_id"`
	GroupId          uint64   `json:"group_id"`
	GroupName        string   `json:"group_name"`
	OwnerUser        string   `json:"owner_user"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Access           string   `json:"access"`
	MaxPlayers       uint8    `json:"max_players"`
	VisitCount       uint64   `json:"visit_count"`
	ActivePlayers    uint64   `json:"active_players"`
	CreatedAt        uint64   `json:"created_at"`
	UpdatedAt        uint64   `json:"updated_at"`
	FirstPublishedAt uint64   `json:"first_published_at"`
	ThumbnailUrl     string   `json:"thumbnail_url"`
	AgeRating        string   `json:"age_rating"`
	ContentWarnings  []string `json:"content_warnings"`
	Review           struct {
		Up   uint64 `json:"up"`
		Down uint64 `json:"down"`
	} `json:"review"`
}

type GetPlacesResponse struct {
	Places []Place `json:"places"`
}

type User struct {
	Id                     int    `json:"id"`
	Email                  string `json:"email"`
	Username               string `json:"username"`
	Role                   string `json:"role"`
	Status                 int    `json:"status"`
	Balance                string `json:"balance"`
	Tier                   string `json:"tier"`
	DateOfBirth            string `json:"date_of_birth"`
	CreatedAt              int    `json:"created_at"`
	CreatorBlacklisted     bool   `json:"creator_blacklisted"`
	ActiveCreatorBlacklist bool   `json:"active_creator_blacklist"`
}

type LoginRequest struct {
	Identifier   string `json:"identifier"`
	Password     string `json:"password"`
	RememberMe   bool   `json:"remember_me"`
	CaptchaToken string `json:"captcha_token"`
}

type LoginMfaResponse struct {
	MfaRequired bool   `json:"mfa_required"`
	MfaToken    string `json:"mfa_token"`
}

type LoginSuccessful struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}
