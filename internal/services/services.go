package services

import (
	"context"
	"go_learning_echo_gokit/internal/repository"
)

// Interface = contrat du service
type Service interface {
	CreateEleve(ctx context.Context, req CreateEleveRequest) (repository.Eleve, error)
	// GetEleveById(ctx context.Context, id string) (repository.Eleve, error)
	ListEleves(ctx context.Context) ([]repository.Eleve, error)
	// PatchEleve(ctx context.Context, id string) (repository.Eleve, error)
	// PutEleve(ctx context.Context, id string) (repository.Eleve, error)
}

// Structure pour préciser ce que l'utlisateur peut envoyer  
type CreateEleveRequest struct {
	FirstName     string
	LastName      string
	Ville         string
	Age           int64
	ParentContact string
}

// Implémentation du service 
type service struct {
	repo repository.Querier
}

// constructeur des requetes le coeur même du fichier service
func NewService(repo repository.Querier) Service {
	return &service{repo: repo}
}

// GET ALL
func (s *service) ListEleves(ctx context.Context) ([]repository.Eleve, error) {
	return s.repo.ListEleves(ctx)
}

// CREATE
func (s *service) CreateEleve(ctx context.Context, req CreateEleveRequest) (repository.Eleve, error) {
	return s.repo.CreateEleve(ctx, repository.CreateEleveParams{
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Age:           req.Age,
		Ville:         req.Ville,
		ParentContact: req.ParentContact,
	})
}