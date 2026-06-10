package services

import (
	"errors"
	"sort"
	"strings"

	"backend/internal/models"
	"backend/internal/repositories"
)

var (
	ErrInvalidInput        = errors.New("dados invalidos")
	ErrResponsibleRequired = errors.New("responsavel obrigatorio para atribuicao manual")
	ErrNoResponsibles      = errors.New("nenhum responsavel ativo disponivel")
	ErrResponsibleNotFound = errors.New("responsavel nao encontrado")
)

type ChamadoService struct {
	repository repositories.ChamadoRepository
}

func NewChamadoService(repository repositories.ChamadoRepository) *ChamadoService {
	return &ChamadoService{repository: repository}
}

func (s *ChamadoService) ListResponsibles() ([]models.Responsible, error) {
	return s.repository.ListResponsibles()
}

func (s *ChamadoService) CreateResponsible(input models.CreateResponsibleInput) (models.Responsible, error) {
	name := strings.TrimSpace(input.Name)
	if len(name) < 2 {
		return models.Responsible{}, ErrInvalidInput
	}

	return s.repository.CreateResponsible(name)
}

func (s *ChamadoService) ListChamados(filters models.ChamadoFilters) ([]models.Chamado, error) {
	return s.repository.ListChamados(filters)
}

func (s *ChamadoService) GetChamado(id int64) (models.Chamado, error) {
	return s.repository.GetChamado(id)
}

func (s *ChamadoService) Stats() (models.ChamadoStats, error) {
	return s.repository.Stats()
}

func (s *ChamadoService) CreateChamado(input models.CreateChamadoInput) (models.Chamado, error) {
	chamado, err := s.buildChamado(input)
	if err != nil {
		return models.Chamado{}, err
	}

	return s.repository.CreateChamado(chamado)
}

func (s *ChamadoService) UpdateChamado(id int64, input models.UpdateChamadoInput) (models.Chamado, error) {
	if _, err := s.repository.GetChamado(id); err != nil {
		return models.Chamado{}, err
	}

	chamado, err := s.buildChamado(input)
	if err != nil {
		return models.Chamado{}, err
	}

	return s.repository.UpdateChamado(id, chamado)
}

func (s *ChamadoService) DeleteChamado(id int64) error {
	return s.repository.DeleteChamado(id)
}

func (s *ChamadoService) buildChamado(input models.CreateChamadoInput) (models.Chamado, error) {
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)

	if title == "" || description == "" || !input.Priority.IsValid() || !input.Status.IsValid() || !input.AssignmentMode.IsValid() {
		return models.Chamado{}, ErrInvalidInput
	}

	responsibleID, err := s.resolveResponsibleID(input)
	if err != nil {
		return models.Chamado{}, err
	}

	return models.Chamado{
		Title:         title,
		Description:   description,
		Priority:      input.Priority,
		Status:        input.Status,
		ResponsibleID: responsibleID,
	}, nil
}

func (s *ChamadoService) resolveResponsibleID(input models.CreateChamadoInput) (int64, error) {
	if input.AssignmentMode == models.AssignmentModeManual {
		if input.ResponsibleID == nil || *input.ResponsibleID <= 0 {
			return 0, ErrResponsibleRequired
		}
		if !s.responsibleExists(*input.ResponsibleID) {
			return 0, ErrResponsibleNotFound
		}

		return *input.ResponsibleID, nil
	}

	return s.autoAssignResponsible()
}

func (s *ChamadoService) autoAssignResponsible() (int64, error) {
	responsibles, err := s.repository.ListResponsibles()
	if err != nil {
		return 0, err
	}
	if len(responsibles) == 0 {
		return 0, ErrNoResponsibles
	}

	counts, err := s.repository.CountOpenChamadosByResponsible()
	if err != nil {
		return 0, err
	}

	sort.Slice(responsibles, func(i, j int) bool {
		leftCount := counts[responsibles[i].ID]
		rightCount := counts[responsibles[j].ID]
		if leftCount == rightCount {
			return responsibles[i].ID < responsibles[j].ID
		}

		return leftCount < rightCount
	})

	return responsibles[0].ID, nil
}

func (s *ChamadoService) responsibleExists(id int64) bool {
	responsibles, err := s.repository.ListResponsibles()
	if err != nil {
		return false
	}

	for _, responsible := range responsibles {
		if responsible.ID == id {
			return true
		}
	}

	return false
}
