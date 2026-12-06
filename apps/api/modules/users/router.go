package users

import (
	"net/http"

	"github.com/FacileStudio/tronc/httpjson"
	"github.com/momoirodouhu/Agenda/apps/api/modules/auth"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes wires the authenticated user, profile and API token
// endpoints.
func RegisterRoutes(router chi.Router, service *Service, authService *auth.Service) {
	router.Route("/users", func(router chi.Router) {
		router.With(authService.RequireAuth).Get("/", func(w http.ResponseWriter, request *http.Request) {
			resp, err := service.controller.list(request.Context())
			if err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusOK, resp)
		})

		router.With(authService.RequireAuth).Get("/me", func(w http.ResponseWriter, request *http.Request) {
			resp, err := service.controller.me(request.Context())
			if err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusOK, resp)
		})

		router.With(authService.RequireAuth).Patch("/me", func(w http.ResponseWriter, request *http.Request) {
			var req UpdateRequest
			if err := httpjson.DecodeJSON(w, request, &req); err != nil {
				httpjson.WriteError(w, err)
				return
			}

			resp, err := service.controller.updateMe(request, &req)
			if err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusOK, resp)
		})

		router.With(authService.RequireAuth).Get("/me/api-tokens", func(w http.ResponseWriter, request *http.Request) {
			resp, err := service.controller.listApiTokens(request.Context())
			if err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusOK, resp)
		})

		router.With(authService.RequireAuth).Post("/me/api-tokens", func(w http.ResponseWriter, request *http.Request) {
			var req CreateApiTokenRequest
			if err := httpjson.DecodeJSON(w, request, &req); err != nil {
				httpjson.WriteError(w, err)
				return
			}
			resp, err := service.controller.createApiToken(request.Context(), &req)
			if err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusCreated, resp)
		})

		router.With(authService.RequireAuth).Delete("/me/api-tokens/{id}", func(w http.ResponseWriter, request *http.Request) {
			if err := service.controller.deleteApiToken(request.Context(), chi.URLParam(request, "id")); err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusOK, DeletedResponse{Deleted: true})
		})

		router.With(authService.RequireAuth).Get("/{id}", func(w http.ResponseWriter, request *http.Request) {
			resp, err := service.controller.get(request.Context(), chi.URLParam(request, "id"))
			if err != nil {
				httpjson.WriteError(w, err)
				return
			}
			httpjson.WriteJSON(w, http.StatusOK, resp)
		})
	})
}
