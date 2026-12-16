package node

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/rocket-pool/smartnode/rocketpool/node/collectors"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
)

func runMetricsServer(ctx context.Context, s *task.Services, logger log.ColorLogger, stateLocker *collectors.StateLocker) error {
	c, cfg, rp, bc := s.Cmd, s.Cfg, s.RP, s.BC
	ec, err := services.GetEthClient(c)
	if err != nil {
		return err
	}

	// Return if metrics are disabled
	if cfg.EnableMetrics.Value == false {
		if strings.ToLower(os.Getenv("ENABLE_METRICS")) == "true" {
			logger.Printlnf("ENABLE_METRICS override set to true, will start Metrics exporter anyway!")
		} else {
			return nil
		}
	}

	// Create the collectors
	demandCollector := collectors.NewDemandCollector(rp, stateLocker)
	performanceCollector := collectors.NewPerformanceCollector(rp, stateLocker)
	supplyCollector := collectors.NewSupplyCollector(rp, stateLocker)
	rplCollector := collectors.NewRplCollector(rp, cfg, stateLocker)
	odaoCollector := collectors.NewOdaoCollector(rp, stateLocker)
	nodeCollector := collectors.NewNodeCollector(rp, bc, ec, s.NodeAddress, cfg, stateLocker)
	trustedNodeCollector := collectors.NewTrustedNodeCollector(rp, bc, s.NodeAddress, cfg, stateLocker)
	beaconCollector := collectors.NewBeaconCollector(rp, bc, ec, s.NodeAddress, stateLocker)
	smoothingPoolCollector := collectors.NewSmoothingPoolCollector(rp, stateLocker)
	governanceCollector := collectors.NewGovernanceCollector(rp)
	versionUpdateCollector := collectors.NewVersionUpdateCollector(logger.Printlnf)

	// Set up Prometheus
	registry := prometheus.NewRegistry()
	registry.MustRegister(demandCollector)
	registry.MustRegister(performanceCollector)
	registry.MustRegister(supplyCollector)
	registry.MustRegister(rplCollector)
	registry.MustRegister(odaoCollector)
	registry.MustRegister(nodeCollector)
	registry.MustRegister(trustedNodeCollector)
	registry.MustRegister(beaconCollector)
	registry.MustRegister(smoothingPoolCollector)
	registry.MustRegister(governanceCollector)
	registry.MustRegister(versionUpdateCollector)
	if endpoints := cfg.Smartnode.GetClockDiffEndpoints(); len(endpoints) > 0 {
		registry.MustRegister(collectors.NewClockDiffCollector(endpoints, logger.Printlnf))
	}

	// RocketDash supports Ethereum mainnet and Hoodi.
	if chainID := cfg.Smartnode.GetChainID(); chainID == 1 || chainID == 560048 {
		registry.MustRegister(collectors.NewRocketDashCollector(rp, cfg, ec, bc, s.NodeAddress))
	}

	// Start the HTTP server
	handler := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	metricsAddress := c.Root().String("metricsAddress")
	metricsPort := uint(c.Root().Uint64("metricsPort"))
	if metricsPort == 0 {
		metricsPort = uint(cfg.NodeMetricsPort.Value.(uint16))
	}
	logger.Printlnf("Starting metrics exporter on %s:%d.", metricsAddress, metricsPort)
	metricsPath := "/metrics"
	mux := http.NewServeMux()
	mux.Handle(metricsPath, handler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(`<html>
            <head><title>Rocket Pool Metrics Exporter</title></head>
            <body>
            <h1>Rocket Pool Metrics Exporter</h1>
            <p><a href='` + metricsPath + `'>Metrics</a></p>
            </body>
            </html>`,
		))
		if err != nil {
			logger.Printlnf("Error writing metrics exporter HTML: %v", err)
		}
	})
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", metricsAddress, metricsPort),
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	if err = srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("Error running HTTP server: %w", err)
	}

	return nil

}
