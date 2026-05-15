package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/StrelaDevelop/Backend/internal/model"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
)

type MarkingHandler interface {
	Routes() chi.Router
}

type markingHandler struct {
	marking service.MarkingService
}

func NewMarkingHandler(marking service.MarkingService) MarkingHandler {
	return &markingHandler{marking: marking}
}

func (h *markingHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/check", h.handleCheck)
	return r
}

func (h *markingHandler) handleCheck(w http.ResponseWriter, r *http.Request) {
	req := model.MarkingCheckRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		util.RespondWithValidationError(w, map[string]string{"code": "DataMatrix-код не указан"})
		return
	}

	result, err := h.marking.Check(r.Context(), req.Code)
	if errors.Is(err, service.ErrMarkingCodeRequired) {
		util.RespondWithValidationError(w, map[string]string{"code": "DataMatrix-код не указан"})
		return
	} else if err != nil {
		log.Printf("marking check handler failed: %v", err)
		respondWithGatewayError(w, "Не удалось проверить код маркировки")
		return
	}

	util.RespondWithDocument(w, result)
}

func respondWithGatewayError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": "GATEWAY_ERROR", "message": message})
}
