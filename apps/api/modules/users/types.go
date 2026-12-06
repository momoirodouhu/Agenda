package users

// User is the public profile of an account.
type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Name         string `json:"name"`
	AvatarURL    string `json:"avatar_url"`
	AvatarSource string `json:"avatar_source"`
	Locale       string `json:"locale"`
	CreatedAt    string `json:"created_at"`
}

// MeResponse returns the calling user's own profile.
type MeResponse struct {
	User User `json:"user"`
}

// ListResponse returns all users visible to the caller.
type ListResponse struct {
	Users []User `json:"users"`
}

// UpdateRequest edits a user's profile. Nil fields are left unchanged.
type UpdateRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}

// ApiToken is the public metadata of an issued API token (never the secret).
type ApiToken struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"created_at"`
	LastUsedAt string `json:"last_used_at,omitempty"`
}

// ApiTokensResponse lists the caller's active API tokens.
type ApiTokensResponse struct {
	Tokens []ApiToken `json:"tokens"`
}

// ApiTokenResponse carries a freshly issued API token, shown only once.
type ApiTokenResponse struct {
	ID        string `json:"id"`
	Token     string `json:"token"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

// CreateApiTokenRequest names a new API token.
type CreateApiTokenRequest struct {
	Name string `json:"name"`
}

// DeletedResponse reports the deletion of a resource.
type DeletedResponse struct {
	Deleted bool `json:"deleted"`
}
