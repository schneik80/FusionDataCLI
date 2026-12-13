package server

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/schneik80/FusionDataCLI/api"
)

// handleUses is polymorphic, mirroring the TUI's Uses tab:
//   - designs: the direct children of the design's root model (query: modelId)
//   - drawings: the source design the drawing was made from
//     (query: hubId, drawingItemId)
//
// Both shapes return a list of ComponentRef rows.
func (s *Server) handleUses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	modelID := q.Get("modelId")
	hubID := q.Get("hubId")
	drawingItemID := q.Get("drawingItemId")

	if modelID == "" && (hubID == "" || drawingItemID == "") {
		writeError(w, http.StatusBadRequest, "provide either modelId, or both hubId and drawingItemId")
		return
	}

	ctx, cancel := s.reqCtx(r)
	defer cancel()
	token, ok := s.token(ctx, w, r)
	if !ok {
		return
	}

	var (
		refs []api.ComponentRef
		err  error
	)
	if modelID != "" {
		refs, err = api.GetOccurrences(ctx, token, modelID)
	} else {
		refs, err = api.GetDrawingSource(ctx, token, hubID, drawingItemID)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, componentRefDTOs(refs))
}

// handleWhereUsed -> api.GetWhereUsed (query: hubId, itemId). v3 answers
// where-used on the item, not the model; the api layer filters the rows down
// to direct parents.
func (s *Server) handleWhereUsed(w http.ResponseWriter, r *http.Request) {
	hubID, ok := reqParam(w, r, "hubId")
	if !ok {
		return
	}
	itemID, ok := reqParam(w, r, "itemId")
	if !ok {
		return
	}
	ctx, cancel := s.reqCtx(r)
	defer cancel()
	token, ok := s.token(ctx, w, r)
	if !ok {
		return
	}
	refs, err := api.GetWhereUsed(ctx, token, hubID, itemID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, componentRefDTOs(refs))
}

// handleDrawings -> api.GetDrawingsForDesign (query: hubId, designItemId).
func (s *Server) handleDrawings(w http.ResponseWriter, r *http.Request) {
	hubID, ok := reqParam(w, r, "hubId")
	if !ok {
		return
	}
	designItemID, ok := reqParam(w, r, "designItemId")
	if !ok {
		return
	}
	ctx, cancel := s.reqCtx(r)
	defer cancel()
	token, ok := s.token(ctx, w, r)
	if !ok {
		return
	}
	refs, err := api.GetDrawingsForDesign(ctx, token, hubID, designItemID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, drawingRefDTOs(refs))
}

// classifyTimeout is generous, as in the TUI: a classification page may sit
// out a throttle pause or wait for the background point budget.
const classifyTimeout = 90 * time.Second

// handleClassify -> api.ClassifyContents (query: hubId, containerId,
// isProject, limit, cursor). One request tags one page of a folder's (or a
// project root's) designs as assembly or part and returns each design's root
// model id, which the details panel needs for thumbnails, properties and
// Uses. The frontend walks the pages with the returned cursor.
//
// The request runs as api background work: the tags are decoration, so they
// wait while the minute's query points are mostly spent rather than crowding
// out navigation.
func (s *Server) handleClassify(w http.ResponseWriter, r *http.Request) {
	hubID, ok := reqParam(w, r, "hubId")
	if !ok {
		return
	}
	containerID, ok := reqParam(w, r, "containerId")
	if !ok {
		return
	}
	q := r.URL.Query()
	isProject := q.Get("isProject") == "true"
	limit := api.ClassifyPageSize
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = n
	}

	ctx, cancel := context.WithTimeout(r.Context(), classifyTimeout)
	defer cancel()
	token, ok := s.token(ctx, w, r)
	if !ok {
		return
	}
	rows, next, err := api.ClassifyContents(api.Background(ctx), token, hubID, containerID, isProject, limit, q.Get("cursor"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, classifyPageDTO(rows, next))
}

// handleThumbnail -> thumbnail generation status (query: modelId). The frontend
// polls this while PENDING. Cached terminal statuses (SUCCESS/FAILED) are
// served without an APS round trip, but
// PENDING is always re-queried so polling can observe it turning SUCCESS.
func (s *Server) handleThumbnail(w http.ResponseWriter, r *http.Request) {
	modelID, ok := reqParam(w, r, "modelId")
	if !ok {
		return
	}
	if status, url, _, ok := s.thumbs.meta(modelID); ok &&
		(status == api.ThumbnailStatusSuccess || status == api.ThumbnailStatusFailed) {
		writeJSON(w, http.StatusOK, ThumbnailDTO{Status: status, SignedURL: url})
		return
	}
	ctx, cancel := s.reqCtx(r)
	defer cancel()
	token, ok := s.token(ctx, w, r)
	if !ok {
		return
	}
	status, signedURL, err := api.GetThumbnail(ctx, token, modelID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.thumbs.putMeta(modelID, status, signedURL)
	if status == api.ThumbnailStatusSuccess && signedURL != "" {
		s.warmThumbnail(modelID, signedURL)
	}
	writeJSON(w, http.StatusOK, ThumbnailDTO{Status: status, SignedURL: signedURL})
}

// handleThumbnailImage streams the thumbnail PNG itself (query: modelId), serving
// the browser a same-origin image instead of handing it the cross-origin APS
// signed URL. Bytes are cached (pre-warmed once the status is SUCCESS), so repeat
// views and other clients are served from memory. A not-yet-ready or absent
// thumbnail returns 404 so the <img> onError can hide it.
func (s *Server) handleThumbnailImage(w http.ResponseWriter, r *http.Request) {
	modelID, ok := reqParam(w, r, "modelId")
	if !ok {
		return
	}
	if png, ctype, ok := s.thumbs.image(modelID); ok {
		writeImage(w, png, ctype)
		return
	}

	ctx, cancel := s.reqCtx(r)
	defer cancel()

	status, url, fresh, ok := s.thumbs.meta(modelID)
	// A cached terminal FAILED means there's no image to fetch — short-circuit
	// with 404 rather than re-spending an APS round trip to confirm.
	if ok && status == api.ThumbnailStatusFailed {
		writeError(w, http.StatusNotFound, "thumbnail not available")
		return
	}
	if !(ok && fresh && status == api.ThumbnailStatusSuccess) {
		token, ok := s.token(ctx, w, r)
		if !ok {
			return
		}
		st, u, err := api.GetThumbnail(ctx, token, modelID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		s.thumbs.putMeta(modelID, st, u)
		status, url = st, u
	}
	if status != api.ThumbnailStatusSuccess || url == "" {
		writeError(w, http.StatusNotFound, "thumbnail not available")
		return
	}

	png, ctype, err := api.FetchThumbnailImage(ctx, url)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.thumbs.putImage(modelID, png, ctype)
	writeImage(w, png, ctype)
}

// warmThumbnail fetches and caches a thumbnail's bytes in the background,
// bounded by warmSem. Best-effort: if the warmer is saturated or the fetch
// fails, the image proxy fetches on demand instead.
func (s *Server) warmThumbnail(modelID, url string) {
	if _, _, ok := s.thumbs.image(modelID); ok {
		return // already have the bytes
	}
	select {
	case s.warmSem <- struct{}{}:
	default:
		return // warmer busy; the proxy will fetch on demand
	}
	go func() {
		defer func() { <-s.warmSem }()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		png, ctype, err := api.FetchThumbnailImage(ctx, url)
		if err != nil {
			s.logger.Debug("thumbnail warm failed", "modelId", modelID, "err", err)
			return
		}
		s.thumbs.putImage(modelID, png, ctype)
	}()
}

// writeImage writes image bytes with a private caching header (it's the
// authenticated user's data, not shareable by intermediaries).
func writeImage(w http.ResponseWriter, data []byte, contentType string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
