package auth

// JwtRequest - модель запроса (логин и пароль)
type JwtRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// JwtResponse - модель ответа
type JwtResponse struct {
	Type         string `json:"type"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// RefreshJwtRequest - рефреш токен в запросе
type RefreshJwtRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}
