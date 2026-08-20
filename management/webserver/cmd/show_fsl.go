package cmd

import (
	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/pkg/database"
	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/pkg/fvm"
)

func ShowFSL() (string, error) {
	return fvm.GenerateFullFSL(database.GetDB().DB)
}
