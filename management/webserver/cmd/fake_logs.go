package cmd

import "github.com/hitechcloudvn/HiTechCloud_vCWAF/management/webserver/model"

func FakeLogs() {
	model.InitDetectLogSamples()
}
