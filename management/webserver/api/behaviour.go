package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/api/response"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/model"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/pkg/database"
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
