package api

import (
	"encoding/json"
	"net/http"

	"SentinelGo/internal/audit"
	"SentinelGo/internal/engine"
)

type Handler struct {
	Evaluator *engine.Evaluator
	Logger    *audit.Logger
}

type EvalRequest struct {
	Role   string `json:"role"`
	Action string `json:"action"`
}

type EvalResponse struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
}

func (h *Handler) Evaluate(w http.ResponseWriter, r *http.Request) {
	var req EvalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	allowed, reason := h.Evaluator.Evaluate(req.Role, req.Action)
	decision := "DENY"
	if allowed {
		decision = "ALLOW"
	}

	h.Logger.Append(req.Role, req.Action, decision)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(EvalResponse{
		Decision: decision,
		Reason:   reason,
	})
}

func (h *Handler) Audit(w http.ResponseWriter, r *http.Request) {
	role := r.Header.Get("X-Role")
	if !h.Evaluator.HasPermission(role, "audit") {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.Logger.All())
}

func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	role := r.Header.Get("X-Role")
	if !h.Evaluator.HasPermission(role, "audit") {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{
		"valid": h.Logger.Verify(),
	})
}
