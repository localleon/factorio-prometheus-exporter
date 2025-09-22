package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// FactorioMetrics holds all Prometheus metrics for Factorio stats
type FactorioMetrics struct {
	// Game info metrics
	GameID     prometheus.Gauge
	InGameTime prometheus.Gauge

	// Item metrics - gauges since these represent current totals
	RocketsLaunched *prometheus.GaugeVec

	// Kill metrics - counters since kills accumulate over time
	KillCounts *prometheus.GaugeVec

	// Item metrics - gauges since these represent current totals
	ItemCounts *prometheus.GaugeVec

	// Item output metrics - gauges for item production output
	ItemOutputCounts *prometheus.GaugeVec

	// Fluid metrics - gauges for current fluid amounts
	FluidAmounts *prometheus.GaugeVec

	// Build metrics - counters since builds accumulate over time
	BuildCounts *prometheus.GaugeVec

	// Electric metrics - gauges for current electric production/consumption
	ElectricAmounts *prometheus.GaugeVec
}

// NewFactorioMetrics creates and registers all Prometheus metrics
func NewFactorioMetrics() *FactorioMetrics {
	return &FactorioMetrics{
		GameID: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "factorio_game_id",
			Help: "The current Factorio game ID",
		}),

		InGameTime: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "factorio_in_game_time_ticks",
			Help: "The current in-game time in ticks",
		}),
		RocketsLaunched: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_rockets_launched_total",
			Help: "Total number of rockets launched",
		}, []string{"rocket"}),
		KillCounts: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_kills_total",
			Help: "Total number of entities/items killed",
		}, []string{"item"}),

		ItemCounts: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_items_total",
			Help: "Total number of items produced/obtained",
		}, []string{"item"}),

		ItemOutputCounts: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_items_output_total",
			Help: "Total number of items produced via output statistics",
		}, []string{"item"}),

		FluidAmounts: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_fluids_amount",
			Help: "Current amount of fluids",
		}, []string{"fluid"}),

		BuildCounts: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_builds_total",
			Help: "Total number of items built/constructed",
		}, []string{"item"}),

		ElectricAmounts: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "factorio_electric_amount",
			Help: "Current electric production/consumption amounts",
		}, []string{"source"}),
	}
}

// Reset clears all metrics - useful when reloading stats
func (fm *FactorioMetrics) Reset() {
	fm.KillCounts.Reset()
	fm.ItemCounts.Reset()
	fm.ItemOutputCounts.Reset()
	fm.FluidAmounts.Reset()
	fm.BuildCounts.Reset()
	fm.ElectricAmounts.Reset()
}
