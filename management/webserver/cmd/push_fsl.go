package cmd

import (
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/pkg/database"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/pkg/fvm"
)

func PushFSL() error {
	return fvm.PushFSL(database.GetDB().DB)
}
