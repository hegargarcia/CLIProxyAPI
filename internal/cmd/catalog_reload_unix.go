//go:build unix

package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	log "github.com/sirupsen/logrus"
)

func watchCatalogReload(ctx context.Context) {
	requests := make(chan os.Signal, 1)
	signal.Notify(requests, syscall.SIGUSR1)
	go func() {
		defer signal.Stop(requests)
		for {
			select {
			case <-ctx.Done():
				return
			case <-requests:
				result, err := registry.RefreshModelCatalogs(ctx)
				if err != nil {
					log.WithError(err).Warn("SIGUSR1 catalog refresh failed")
					continue
				}
				log.WithField("changed", result.ChangedProviders).Info("SIGUSR1 catalog refresh completed")
			}
		}
	}()
}
