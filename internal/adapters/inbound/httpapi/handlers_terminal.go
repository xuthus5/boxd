package httpapi

import "net/http"

func (s *Server) registerTerminalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/terminal", s.handleTerminalAccess)
	mux.HandleFunc("POST /api/v1/terminal/refresh", s.handleTerminalRefresh)
}

func (s *Server) handleTerminalAccess(w http.ResponseWriter, r *http.Request) {
	access, err := s.app.Terminal().Access(r.Context(), false)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, access)
}

func (s *Server) handleTerminalRefresh(w http.ResponseWriter, r *http.Request) {
	access, err := s.app.Terminal().Access(r.Context(), true)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	s.logs.add("info", "terminal", "terminal addresses refreshed", map[string]any{"configured": access.Configured})
	writeJSON(w, http.StatusOK, access)
}
