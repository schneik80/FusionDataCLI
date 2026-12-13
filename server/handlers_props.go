package server

import (
	"net/http"

	"github.com/schneik80/FusionDataCLI/api"
)

// handleProperties -> api.GetPhysicalProperties (query: modelId). Returns the
// design model's mass/geometry properties. Generation is async, so the
// frontend polls while the status is not yet COMPLETED.
func (s *Server) handleProperties(w http.ResponseWriter, r *http.Request) {
	modelID, ok := reqParam(w, r, "modelId")
	if !ok {
		return
	}
	ctx, cancel := s.reqCtx(r)
	defer cancel()
	token, ok := s.token(ctx, w, r)
	if !ok {
		return
	}
	pp, err := api.GetPhysicalProperties(ctx, token, modelID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, physicalPropertiesDTO(pp))
}
