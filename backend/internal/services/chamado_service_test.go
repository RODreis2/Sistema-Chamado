package services

import (
	"testing"

	"backend/internal/models"
	"backend/internal/repositories"
)

func TestCreateChamadoAutoAssignsResponsibleWithLessOpenChamados(t *testing.T) {
	service := NewChamadoService(repositories.NewInMemoryChamadoRepository())

	tests := []struct {
		title                 string
		expectedResponsibleID int64
	}{
		{title: "Chamado 1", expectedResponsibleID: 1},
		{title: "Chamado 2", expectedResponsibleID: 2},
		{title: "Chamado 3", expectedResponsibleID: 3},
		{title: "Chamado 4", expectedResponsibleID: 1},
	}

	for _, tt := range tests {
		chamado := createAutoChamado(t, service, tt.title, models.StatusOpen)

		if chamado.ResponsibleID != tt.expectedResponsibleID {
			t.Fatalf("expected %s responsible_id %d, got %d", tt.title, tt.expectedResponsibleID, chamado.ResponsibleID)
		}
	}
}

func TestCreateChamadoAutoIgnoresResolvedAndClosedChamados(t *testing.T) {
	service := NewChamadoService(repositories.NewInMemoryChamadoRepository())

	createAutoChamado(t, service, "Chamado resolvido", models.StatusResolved)
	createAutoChamado(t, service, "Chamado fechado", models.StatusClosed)

	next := createAutoChamado(t, service, "Chamado aberto", models.StatusOpen)
	if next.ResponsibleID != 1 {
		t.Fatalf("expected completed chamados not to count as open; got responsible_id %d", next.ResponsibleID)
	}
}

func TestCreateChamadoManualRequiresResponsible(t *testing.T) {
	service := NewChamadoService(repositories.NewInMemoryChamadoRepository())

	_, err := service.CreateChamado(models.CreateChamadoInput{
		Title:          "Computador travou",
		Description:    "Notebook nao inicia.",
		Priority:       models.PriorityHigh,
		Status:         models.StatusOpen,
		AssignmentMode: models.AssignmentModeManual,
	})

	if err != ErrResponsibleRequired {
		t.Fatalf("expected ErrResponsibleRequired, got %v", err)
	}
}

func TestCreateResponsibleAddsActiveResponsibleForAutoAssignment(t *testing.T) {
	service := NewChamadoService(repositories.NewInMemoryChamadoRepository())

	responsible, err := service.CreateResponsible(models.CreateResponsibleInput{Name: "Daniel Rocha"})
	if err != nil {
		t.Fatalf("unexpected error creating responsible: %v", err)
	}
	if responsible.ID != 4 {
		t.Fatalf("expected new responsible id 4, got %d", responsible.ID)
	}

	createAutoChamado(t, service, "Chamado 1", models.StatusOpen)
	createAutoChamado(t, service, "Chamado 2", models.StatusOpen)
	createAutoChamado(t, service, "Chamado 3", models.StatusOpen)
	next := createAutoChamado(t, service, "Chamado 4", models.StatusOpen)

	if next.ResponsibleID != 4 {
		t.Fatalf("expected new responsible to receive next auto assignment, got %d", next.ResponsibleID)
	}
}

func TestCreateResponsibleRequiresName(t *testing.T) {
	service := NewChamadoService(repositories.NewInMemoryChamadoRepository())

	_, err := service.CreateResponsible(models.CreateResponsibleInput{Name: " "})
	if err != ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func createAutoChamado(t *testing.T, service *ChamadoService, title string, status models.ChamadoStatus) models.Chamado {
	t.Helper()

	chamado, err := service.CreateChamado(models.CreateChamadoInput{
		Title:          title,
		Description:    "Descricao do chamado",
		Priority:       models.PriorityMedium,
		Status:         status,
		AssignmentMode: models.AssignmentModeAuto,
	})
	if err != nil {
		t.Fatalf("unexpected error creating chamado: %v", err)
	}

	return chamado
}
