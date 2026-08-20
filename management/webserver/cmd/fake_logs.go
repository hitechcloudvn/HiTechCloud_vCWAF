package cmd

import "hitechcloud-vietnam/hitechcloud-vcwaf-2/management/webserver/model"

func FakeLogs() {
	model.InitDetectLogSamples()
}
