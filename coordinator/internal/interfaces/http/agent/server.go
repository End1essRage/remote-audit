package agent

import (
	"net/http"
	"time"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/application"
	httpsrv "github.com/end1essrage/remote-bash-svc/coordinator/internal/interfaces/http"
	"github.com/end1essrage/remote-bash-svc/helpers/router"
)

type AgentCallbackHandler struct {
	applyAgentCallbackHandler *application.ApplyAgentCallbackHandler
}

func NewAgentCallbackHandler(applyAgentCallbackHandler *application.ApplyAgentCallbackHandler) *AgentCallbackHandler {
	return &AgentCallbackHandler{applyAgentCallbackHandler: applyAgentCallbackHandler}
}

func NewAgentCallbackServer(name, addr string, h *AgentCallbackHandler) (*httpsrv.Server, error) {
	mux, err := router.NewRouter()
	if err != nil {
		return nil, err
	}

	mux.Post("/callback", h.Callback)

	return httpsrv.NewServer(name, addr, mux)
}

// Callback godoc
// @Summary Handle Callback
// @Description handles agent's callback
// @Tags callback
// @Accept json
// @Produce json
// @Param request body CallbackBody true "Callback data"
// @Success 200 OK
// @Failure 400 {object} ErrorResponse "Invalid request"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /agents/callback [post]
func (h *AgentCallbackHandler) Callback(w http.ResponseWriter, r *http.Request) {
	// разбираем запрос
	var req CallbackBody
	if !httpsrv.DecodeJSONBody(w, r, &req) {
		//400
		return
	}

	t, err := time.Parse(time.RFC3339, req.Time)
	if err != nil {
		httpsrv.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid time format should use RFC3339",
		})
		return
	}

	cmd := application.ApplyAgentCallbackCommand{
		User:   req.User,
		Script: req.Script,
		Action: req.Action,
		Time:   t,
	}

	// выполняем команду
	if err := h.applyAgentCallbackHandler.Handle(r.Context(), cmd); err != nil {
		// оборачиваем ошибку и возвращаем ответ
		httpsrv.WriteAppError(w, err)
		return
	}

	httpsrv.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Callback data saved",
	})
}
