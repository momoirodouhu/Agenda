package users

import documentation "github.com/momoirodouhu/Agenda/apps/api/internal/documentation"

var Documentation = documentation.Module{
	Name:        "users",
	Description: "User listing plus current-user retrieval and update routes.",
	Routes: []documentation.Route{
		{
			Method:       "GET",
			Path:         "/users",
			Summary:      "List users",
			Description:  "Returns all authenticated users with profile metadata.",
			Auth:         "bearer token required",
			ResponseBody: ListResponse{},
			Errors: []documentation.Error{
				{Status: 401, Code: "unauthenticated", Description: "Authorization header is missing or invalid."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
		{
			Method:       "GET",
			Path:         "/users/me",
			Summary:      "Return the current user",
			Description:  "Returns the authenticated user with profile metadata.",
			Auth:         "bearer token required",
			ResponseBody: MeResponse{},
			Errors: []documentation.Error{
				{Status: 401, Code: "unauthenticated", Description: "Authorization header is missing or invalid."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
		{
			Method:       "PATCH",
			Path:         "/users/me",
			Summary:      "Update the current user",
			Description:  "Updates the authenticated user's name and/or email.",
			Auth:         "bearer token required",
			RequestBody:  UpdateRequest{},
			ResponseBody: MeResponse{},
			Errors: []documentation.Error{
				{Status: 400, Code: "invalid_argument", Description: "Invalid JSON body or invalid update input."},
				{Status: 401, Code: "unauthenticated", Description: "Auth is missing or invalid."},
				{Status: 404, Code: "not_found", Description: "The authenticated user no longer exists."},
				{Status: 409, Code: "already_exists", Description: "A user with the same email already exists."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
		{
			Method:      "GET",
			Path:        "/users/{id}",
			Summary:     "Return one user",
			Description: "Returns a single user's profile metadata by ID.",
			Auth:        "bearer token required",
			PathParams: []documentation.Field{
				{Name: "id", Type: "string", Description: "User ID."},
			},
			ResponseBody: MeResponse{},
			Errors: []documentation.Error{
				{Status: 401, Code: "unauthenticated", Description: "Authorization header is missing or invalid."},
				{Status: 404, Code: "not_found", Description: "No user with that ID."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
		{
			Method:       "GET",
			Path:         "/users/me/api-tokens",
			Summary:      "List API tokens",
			Description:  "Returns the current user's active API tokens without ever returning the token secrets.",
			Auth:         "bearer token required",
			ResponseBody: ApiTokensResponse{},
			Errors: []documentation.Error{
				{Status: 401, Code: "unauthenticated", Description: "Authorization header is missing or invalid."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
		{
			Method:       "POST",
			Path:         "/users/me/api-tokens",
			Summary:      "Create an API token",
			Description:  "Issues a new API token and returns it once — it cannot be read back afterwards.",
			Auth:         "bearer token required",
			RequestBody:  CreateApiTokenRequest{},
			ResponseBody: ApiTokenResponse{},
			Errors: []documentation.Error{
				{Status: 400, Code: "invalid_argument", Description: "Invalid JSON body or missing token name."},
				{Status: 401, Code: "unauthenticated", Description: "Authorization header is missing or invalid."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
		{
			Method:      "DELETE",
			Path:        "/users/me/api-tokens/{id}",
			Summary:     "Revoke an API token",
			Description: "Deletes one of the authenticated user's API tokens by ID.",
			Auth:        "bearer token required",
			PathParams: []documentation.Field{
				{Name: "id", Type: "string", Description: "API token ID."},
			},
			ResponseBody: DeletedResponse{},
			Errors: []documentation.Error{
				{Status: 400, Code: "invalid_argument", Description: "Invalid API token ID."},
				{Status: 401, Code: "unauthenticated", Description: "Authorization header is missing or invalid."},
				{Status: 404, Code: "not_found", Description: "No API token with that ID."},
				{Status: 500, Code: "internal", Description: "Unexpected server error."},
			},
		},
	},
}
