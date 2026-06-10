package repositories

import (
	"testing"

	"backend/internal/models"
)

func TestInMemoryListChamadosAppliesFilters(t *testing.T) {
	repository := NewInMemoryChamadoRepository()
	createRepositoryChamado(t, repository, "Impressora", models.PriorityHigh, models.StatusOpen, 1)
	createRepositoryChamado(t, repository, "Cadeira", models.PriorityLow, models.StatusResolved, 2)

	status := models.StatusOpen
	priority := models.PriorityHigh
	responsibleID := int64(1)

	chamados, err := repository.ListChamados(models.ChamadoFilters{
		Status:        &status,
		Priority:      &priority,
		ResponsibleID: &responsibleID,
		Search:        "impressora",
	})
	if err != nil {
		t.Fatalf("unexpected error listing chamados: %v", err)
	}

	if len(chamados) != 1 {
		t.Fatalf("expected 1 filtered chamado, got %d", len(chamados))
	}
	if chamados[0].Title != "Impressora" {
		t.Fatalf("expected Impressora, got %s", chamados[0].Title)
	}
}

func TestInMemoryStatsCountsTicketsByStatusAndPriority(t *testing.T) {
	repository := NewInMemoryChamadoRepository()
	createRepositoryChamado(t, repository, "Aberto", models.PriorityHigh, models.StatusOpen, 1)
	createRepositoryChamado(t, repository, "Em andamento", models.PriorityMedium, models.StatusInProgress, 2)
	createRepositoryChamado(t, repository, "Resolvido", models.PriorityLow, models.StatusResolved, 3)
	createRepositoryChamado(t, repository, "Fechado", models.PriorityHigh, models.StatusClosed, 1)

	stats, err := repository.Stats()
	if err != nil {
		t.Fatalf("unexpected error getting stats: %v", err)
	}

	if stats.Total != 4 || stats.Open != 1 || stats.InProgress != 1 || stats.Resolved != 1 || stats.HighPriority != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func createRepositoryChamado(t *testing.T, repository *InMemoryChamadoRepository, title string, priority models.ChamadoPriority, status models.ChamadoStatus, responsibleID int64) models.Chamado {
	t.Helper()

	chamado, err := repository.CreateChamado(models.Chamado{
		Title:         title,
		Description:   "Descricao do chamado",
		Priority:      priority,
		Status:        status,
		ResponsibleID: responsibleID,
	})
	if err != nil {
		t.Fatalf("unexpected error creating chamado: %v", err)
	}

	return chamado
}
