package metrics

import (
	"github.com/blackwhiser123/factorio-prometheus-exporter-go/internal/parser"
	"github.com/sirupsen/logrus"
)

// UpdateMetrics updates all Prometheus metrics with data from FactorioStats
func (fm *FactorioMetrics) UpdateMetrics(stats *parser.FactorioStats) {
	// Update basic game info
	fm.GameID.Set(stats.GameID)
	fm.InGameTime.Set(float64(stats.InGameTime))

	// Reset all vector metrics to avoid stale data
	fm.Reset()

	// Update rocket launch metrics
	fm.RocketsLaunched.WithLabelValues("rocket").Set(float64(stats.RocketsLaunched))

	// Update kill metrics
	for _, kill := range stats.Kill {
		fm.KillCounts.WithLabelValues(kill.Item).Set(kill.Amount)
	}

	// Update item metrics
	for _, item := range stats.Items {
		fm.ItemCounts.WithLabelValues(item.Item).Set(item.Amount)
	}

	// Update item output metrics
	for _, itemOutput := range stats.ItemsOutput {
		fm.ItemOutputCounts.WithLabelValues(itemOutput.Item).Set(itemOutput.Amount)
	}

	// Update fluid metrics
	for _, fluid := range stats.Fluids {
		fm.FluidAmounts.WithLabelValues(fluid.Item).Set(fluid.Amount)
	}

	// Update build metrics
	for _, build := range stats.Build {
		fm.BuildCounts.WithLabelValues(build.Item).Set(build.Amount)
	}

	// Update electric metrics
	for _, electric := range stats.Electric {
		fm.ElectricAmounts.WithLabelValues(electric.Item).Set(electric.Amount)
	}

	logrus.WithFields(logrus.Fields{
		"game_id":      stats.GameID,
		"in_game_time": stats.InGameTime,
		"kills":        len(stats.Kill),
		"items":        len(stats.Items),
		"items_output": len(stats.ItemsOutput),
		"fluids":       len(stats.Fluids),
		"builds":       len(stats.Build),
		"electrics":    len(stats.Electric),
	}).Debug("Updated Prometheus metrics")
}
