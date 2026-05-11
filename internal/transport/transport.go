package transport

import (
	"go_learning_echo_gokit/internal/endpoint"
	"go_learning_echo_gokit/internal/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

// NewHTTPHandler branche les endpoints sur les routes Echo
func NewHTTPHandler(e *echo.Echo, eps endpoint.Endpoints) {

	// Route POST : Création
	e.POST("/eleves", func(c echo.Context) error {
		var sReq services.CreateEleveRequest
		
		// 1. Decode : JSON -> Service Struct
		if err := c.Bind(&sReq); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid body"})
		}

		// 2. Wrap dans la Request Go-kit
		req := endpoint.CreateEleveRequest{Eleve: sReq}

		// 3. Appel de l'Endpoint
		response, err := eps.CreateEleveEndpoint(c.Request().Context(), req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, err.Error())
		}

		// 4. Encode : Retourne la réponse
		resp := response.(endpoint.CreateEleveResponse)
		if resp.Err != nil {
			return c.JSON(http.StatusUnprocessableEntity, map[string]string{"error": resp.Err.Error()})
		}

		return c.JSON(http.StatusCreated, resp.Data)
	})

	// Route GET : Liste
	e.GET("/eleves", func(c echo.Context) error {
		response, err := eps.ListEleveEndpoint(c.Request().Context(), endpoint.ListElevesRequest{})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, err.Error())
		}

		resp := response.(endpoint.ListEleveReponse)
		return c.JSON(http.StatusOK, resp.Data)
	})
}