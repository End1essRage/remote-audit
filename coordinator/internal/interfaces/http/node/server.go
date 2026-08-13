package node

import (
	"net/http"

	"github.com/end1essrage/remote-bash-svc/coordinator/cmd/docs"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/application"
	httpsrv "github.com/end1essrage/remote-bash-svc/coordinator/internal/interfaces/http"
	"github.com/end1essrage/remote-bash-svc/helpers/router"
)

type NodeHandler struct {
	createScriptHandler *application.CreateScriptHandler
}

func NewNodeHandler(createScriptHandler *application.CreateScriptHandler) *NodeHandler {
	return &NodeHandler{createScriptHandler: createScriptHandler}
}

func NewNodeServer(name, addr string, h *NodeHandler) (*httpsrv.Server, error) {
	mux, err := router.NewRouter(
		router.WithSwaggerDocs("/swagger/coordinator/*", "/swagger/coordinator/doc.json"),
	)
	if err != nil {
		return nil, err
	}

	mux.Post("/create", h.CreateScript)

	mux.HandleFunc("/swagger/coordinator/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(docs.SwaggerInfo.ReadDoc()))
	})

	return httpsrv.NewServer(name, addr, mux)
}

// NodeHandler godoc
// @Summary Creates script on remote host
// @Description Creates script on remote host and installs agent(if needed)
// @Tags node
// @Accept json
// @Produce json
// @Param request body CreateScriptBody true "Host and script data"
// @Success 200 "Success"
// @Failure 400 {object} ErrorResponse "Invalid request"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /nodes/create [post]
func (h *NodeHandler) CreateScript(w http.ResponseWriter, r *http.Request) {
	// разбираем запрос
	var req CreateScriptBody
	if !httpsrv.DecodeJSONBody(w, r, &req) {
		//404
		return
	}

	cmd := application.CreateScriptCommand{
		Host:     req.Host,
		User:     req.User,
		Password: req.Password,
		Template: req.Template,
	}

	// выполняем команду
	if err := h.createScriptHandler.Handle(r.Context(), cmd); err != nil {
		// оборачиваем ошибку и возвращаем ответ
		httpsrv.WriteAppError(w, err)
		return
	}

	httpsrv.WriteJSON(w, http.StatusOK, nil)
}
