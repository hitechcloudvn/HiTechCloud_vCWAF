package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/api/response"
	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/model"
	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/pkg/database"
)

type PostBehaviourRequest struct {
	model.Behaviour
}

func PostBehaviour(c *gin.Context) {
	var params PostBehaviourRequest
	if err := c.BindJSON(&params); err != nil {
		logger.Error(err)
		response.Error(c, response.ErrorParamNotOK, http.StatusInternalServerError)
		return
	}
	db := database.GetDB()
	db.Create(&model.Behaviour{SrcRouter: params.SrcRouter, DstRouter: params.DstRouter})
	response.Success(c, nil)
}
