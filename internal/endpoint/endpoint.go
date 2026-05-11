package endpoint

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"go_learning_echo_gokit/internal/repository"
	"go_learning_echo_gokit/internal/services" 
)

// --- 1. STRUCTURES REQUEST/RESPONSE ---

type CreateEleveRequest struct {
	Eleve services.CreateEleveRequest 
}

type CreateEleveResponse struct {
	Data repository.Eleve `json:"data"`
	Err  error            `json:"error,omitempty"`
}

type ListElevesRequest struct{}

type ListEleveReponse struct {
	Data []repository.Eleve `json:"data"`
	Err  error              `json:"error,omitempty"`
}

// --- 2. STRUCTURE DES ENDPOINTS ---

// Correction ici: On l'appelle "Endpoints" (avec un S) pour correspondre au retour de ta fonction
type Endpoints struct {
	CreateEleveEndpoint endpoint.Endpoint
	ListEleveEndpoint   endpoint.Endpoint
}

// MakeEndpoints assemble le service avec les endpoints génériques
func MakeEndpoints(s services.Service) Endpoints {
	return Endpoints{ // Utilise bien "Endpoints" ici aussi
		CreateEleveEndpoint: makeCreateEleveEndpoint(s),
		ListEleveEndpoint:   makeListEleveEndpoint(s),
	}
}

// --- 3. LES WRAPPERS ---

func makeCreateEleveEndpoint(s services.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateEleveRequest)
		eleve, err := s.CreateEleve(ctx, req.Eleve)
		return CreateEleveResponse{Data: eleve, Err: err}, nil
	}
}

func makeListEleveEndpoint(s services.Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		eleves, err := s.ListEleves(ctx)
		return ListEleveReponse{Data: eleves, Err: err}, nil
	}
}