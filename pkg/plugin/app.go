package plugin

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/resource/httpadapter"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// App is one running instance of the plugin (Grafana creates one per
// org/instance settings combination). It owns the background sync loop.
type App struct {
	backend.CallResourceHandler

	settings AppSettings
	secrets  SecureSettings
	cancel   context.CancelFunc
}

// NewApp is called by the plugin SDK whenever Grafana (re)starts the plugin
// instance — including right after an admin saves new settings on the
// Configuration page, since that triggers Grafana to recreate the instance
// with the fresh jsonData/secureJsonData.
func NewApp(_ context.Context, settings backend.AppInstanceSettings) (instancemgmt.Instance, error) {
	var appSettings AppSettings
	if len(settings.JSONData) > 0 {
		if err := json.Unmarshal(settings.JSONData, &appSettings); err != nil {
			return nil, err
		}
	}
	if appSettings.SyncIntervalMinutes <= 0 {
		appSettings.SyncIntervalMinutes = 15
	}

	secrets := SecureSettings{
		LDAPBindPassword:    settings.DecryptedSecureJSONData["ldapBindPassword"],
		GrafanaServiceToken: settings.DecryptedSecureJSONData["grafanaServiceToken"],
	}

	a := &App{settings: appSettings, secrets: secrets}

	mux := http.NewServeMux()
	mux.HandleFunc("/sync", a.handleSync)
	mux.HandleFunc("/mappings", a.handleMappings)
	mux.HandleFunc("/folders", a.handleFolders)
	a.CallResourceHandler = httpadapter.New(mux)

	syncCtx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	go a.runPeriodicSync(syncCtx)

	return a, nil
}

func (a *App) runPeriodicSync(ctx context.Context) {
	interval := time.Duration(a.settings.SyncIntervalMinutes) * time.Minute
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.DefaultLogger.Info("running scheduled LDAP folder sync")
			runSync(a.settings, a.secrets)
		}
	}
}

// Dispose is called by the SDK when the instance is being replaced (e.g.
// settings changed) or shut down. Stopping the ticker here is what prevents
// old goroutines from piling up across settings reloads.
func (a *App) Dispose() {
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	results := runSync(a.settings, a.secrets)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(results)
}

func (a *App) handleMappings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(a.settings.Mappings)
}

// handleFolders proxies to Grafana's own folder list so the frontend picker
// doesn't need a separate token — it already has one via the plugin.
func (a *App) handleFolders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	gf := newGrafanaClient(a.settings.Grafana.BaseURL, a.secrets.GrafanaServiceToken)
	folders, err := gf.listFolders()
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(folders)
}

func (a *App) CheckHealth(_ context.Context, _ *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	if a.settings.Grafana.BaseURL == "" {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "Grafana base URL not configured"}, nil
	}
	return &backend.CheckHealthResult{Status: backend.HealthStatusOk, Message: "ok"}, nil
}
