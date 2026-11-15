package cmd

import (
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/pkg/database"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/pkg/fvm"
)

func ShowFSL() (string, error) {
	return fvm.GenerateFullFSL(database.GetDB().DB)
}
