package handlers

import (
	"encoding/json"
	"net/http"

	"bfr-webui-go/internal/auth"
	"bfr-webui-go/internal/logger"
	"bfr-webui-go/internal/scrcpy"
)

type ScrcpyHandler struct {
	authMgr *auth.Manager
}

func NewScrcpyHandler(authMgr *auth.Manager) *ScrcpyHandler {
	return &ScrcpyHandler{authMgr: authMgr}
}

func (h *ScrcpyHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	token := h.authMgr.GetTokenFromRequest(r)
	if !h.authMgr.ValidateSession(token) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	logger.Get().Infof("Scrcpy", "Screen control session connected from %s", r.RemoteAddr)
	scrcpy.HandleWebsocket(w, r)
}

// HandleTasks backs the virtual-display task switcher: Samsung Recents is
// bound to the physical display, so BFR lists/switches/closes tasks itself.
func (h *ScrcpyHandler) HandleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		tasks, err := scrcpy.ListVirtualTasks()
		if err != nil {
			http.Error(w, `{"error":"list tasks failed"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tasks": tasks})
	case http.MethodPost:
		var req struct {
			Action string             `json:"action"`
			Task   scrcpy.VirtualTask `json:"task"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
			return
		}
		var err error
		switch req.Action {
		case "front":
			err = scrcpy.BringVirtualTaskToFront(req.Task)
		case "close":
			err = scrcpy.CloseVirtualTask(req.Task.RootTaskID)
		default:
			http.Error(w, `{"error":"unknown action"}`, http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, `{"error":"task action failed"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}
