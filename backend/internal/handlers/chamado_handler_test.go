package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/handlers"
	"backend/internal/repositories"
	"backend/internal/routes"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

func TestCreateResponsibleEndpoint(t *testing.T) {
	router := newTestRouter()

	response := performRequest(router, http.MethodPost, "/api/responsibles", `{"name":"Daniel Rocha"}`)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusCreated, response.Code, response.Body.String())
	}

	var body map[string]any
	decodeResponse(t, response, &body)

	if body["name"] != "Daniel Rocha" {
		t.Fatalf("expected responsible name Daniel Rocha, got %v", body["name"])
	}
	if body["active"] != true {
		t.Fatalf("expected active responsible, got %v", body["active"])
	}
}

func TestCreateTicketManualEndpoint(t *testing.T) {
	router := newTestRouter()

	response := performRequest(router, http.MethodPost, "/api/tickets", `{
		"title":"Computador travou",
		"description":"Notebook nao inicia depois da atualizacao.",
		"priority":"high",
		"status":"open",
		"assignment_mode":"manual",
		"responsible_id":2
	}`)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusCreated, response.Code, response.Body.String())
	}

	var body map[string]any
	decodeResponse(t, response, &body)

	if body["responsible_id"] != float64(2) {
		t.Fatalf("expected responsible_id 2, got %v", body["responsible_id"])
	}
}

func TestCreateTicketAutoEndpointBalancesOpenTickets(t *testing.T) {
	router := newTestRouter()

	createTicket(t, router, "Chamado 1")
	createTicket(t, router, "Chamado 2")
	response := createTicket(t, router, "Chamado 3")

	var body map[string]any
	decodeResponse(t, response, &body)

	if body["responsible_id"] != float64(3) {
		t.Fatalf("expected third auto ticket to be assigned to responsible 3, got %v", body["responsible_id"])
	}
}

func TestListTicketsRejectsInvalidFilters(t *testing.T) {
	router := newTestRouter()

	response := performRequest(router, http.MethodGet, "/api/tickets?priority=urgent", "")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestTicketStatsEndpoint(t *testing.T) {
	router := newTestRouter()
	createTicket(t, router, "Chamado 1")

	response := performRequest(router, http.MethodGet, "/api/tickets/stats", "")

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusOK, response.Code, response.Body.String())
	}

	var body map[string]any
	decodeResponse(t, response, &body)

	if body["total"] != float64(1) || body["open"] != float64(1) {
		t.Fatalf("expected total/open stats to be 1, got %v", body)
	}
}

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	repository := repositories.NewInMemoryChamadoRepository()
	service := services.NewChamadoService(repository)
	handler := handlers.NewChamadoHandler(service)
	router := gin.New()
	routes.Register(router, handler)

	return router
}

func performRequest(router *gin.Engine, method string, path string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	return response
}

func createTicket(t *testing.T, router *gin.Engine, title string) *httptest.ResponseRecorder {
	t.Helper()

	response := performRequest(router, http.MethodPost, "/api/tickets", `{
		"title":"`+title+`",
		"description":"Descricao suficiente para o chamado.",
		"priority":"medium",
		"status":"open",
		"assignment_mode":"auto",
		"responsible_id":null
	}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected created ticket, got status %d with body %s", response.Code, response.Body.String())
	}

	return response
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()

	if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
		t.Fatalf("failed to decode response body %s: %v", response.Body.String(), err)
	}
}
