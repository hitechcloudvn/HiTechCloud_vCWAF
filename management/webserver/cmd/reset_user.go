package cmd

import (
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/model"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/pkg/database"
)

func ResetUser(username string) {
	db := database.GetDB()
	var user model.User
	db.Where(&model.User{Username: username}).First(&user)
	user.LastLoginTime = 0
	db.Save(&user)
}
