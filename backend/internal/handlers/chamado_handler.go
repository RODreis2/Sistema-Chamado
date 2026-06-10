package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"backend/internal/models"
	"backend/internal/repositories"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

type ChamadoHandler struct {
	service *services.ChamadoService
}

func NewChamadoHandler(service *services.ChamadoService) *ChamadoHandler {
	return &ChamadoHandler{service: service}
}

func (h *ChamadoHandler) ListResponsibles(c *gin.Context) {
	responsibles, err := h.service.ListResponsibles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar responsaveis"})
		return
	}

	c.JSON(http.StatusOK, responsibles)
}

func (h *ChamadoHandler) CreateResponsible(c *gin.Context) {
	var input models.CreateResponsibleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "json invalido"})
		return
	}

	responsible, err := h.service.CreateResponsible(input)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, responsible)
}

func (h *ChamadoHandler) ListChamados(c *gin.Context) {
	filters, err := parseChamadoFilters(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filtros invalidos"})
		return
	}

	chamados, err := h.service.ListChamados(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar chamados"})
		return
	}

	c.JSON(http.StatusOK, chamados)
}

func (h *ChamadoHandler) ChamadoStats(c *gin.Context) {
	stats, err := h.service.Stats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar estatisticas"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *ChamadoHandler) GetChamado(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalido"})
		return
	}

	chamado, err := h.service.GetChamado(id)
	if errors.Is(err, repositories.ErrChamadoNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "chamado nao encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar chamado"})
		return
	}

	c.JSON(http.StatusOK, chamado)
}

func (h *ChamadoHandler) DeleteChamado(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalido"})
		return
	}

	if err := h.service.DeleteChamado(id); err != nil {
		respondServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *ChamadoHandler) CreateChamado(c *gin.Context) {
	var input models.CreateChamadoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "json invalido"})
		return
	}

	chamado, err := h.service.CreateChamado(input)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, chamado)
}

func (h *ChamadoHandler) UpdateChamado(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalido"})
		return
	}

	var input models.UpdateChamadoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "json invalido"})
		return
	}

	chamado, err := h.service.UpdateChamado(id, input)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, chamado)
}

func parseChamadoFilters(c *gin.Context) (models.ChamadoFilters, error) {
	var filters models.ChamadoFilters

	if statusValue := c.Query("status"); statusValue != "" {
		status := models.ChamadoStatus(statusValue)
		if !status.IsValid() {
			return filters, services.ErrInvalidInput
		}
		filters.Status = &status
	}

	if priorityValue := c.Query("priority"); priorityValue != "" {
		priority := models.ChamadoPriority(priorityValue)
		if !priority.IsValid() {
			return filters, services.ErrInvalidInput
		}
		filters.Priority = &priority
	}

	if responsibleValue := c.Query("responsible_id"); responsibleValue != "" {
		responsibleID, err := strconv.ParseInt(responsibleValue, 10, 64)
		if err != nil || responsibleID <= 0 {
			return filters, services.ErrInvalidInput
		}
		filters.ResponsibleID = &responsibleID
	}

	filters.Search = c.Query("search")
	return filters, nil
}

func parseIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func respondServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repositories.ErrChamadoNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "recurso nao encontrado"})
	case errors.Is(err, services.ErrInvalidInput), errors.Is(err, services.ErrResponsibleRequired), errors.Is(err, services.ErrNoResponsibles), errors.Is(err, services.ErrResponsibleNotFound):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro interno"})
	}
}
