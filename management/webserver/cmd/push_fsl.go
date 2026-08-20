package cmd

import (
	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/pkg/database"
	"hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/pkg/fvm"
)

func PushFSL() error {
	return fvm.PushFSL(database.GetDB().DB)
}
