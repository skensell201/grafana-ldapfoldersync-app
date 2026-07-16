package main

import (
	"os"

	"github.com/grafana/grafana-plugin-sdk-go/backend/app"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"

	"github.com/iksoftware/grafana-ldapfoldersync-app/pkg/plugin"
)

func main() {
	if err := app.Manage("iksoftware-ldapfoldersync-app", plugin.NewApp, app.ManageOpts{}); err != nil {
		log.DefaultLogger.Error(err.Error())
		os.Exit(1)
	}
}
