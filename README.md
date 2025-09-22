# Factorio Monitoring Setup with Grafana & Prometheus

A complete monitoring solution for Factorio game statistics using Prometheus and Grafana visualization.

## Components

- **Factorio Mod**: `save-stats-every-tick` - Exports game statistics to JSON
- **Prometheus Exporter**: Go-based service that reads Factorio stats and exposes Prometheus metrics
- **Prometheus**: Time-series database for metrics storage
- **Grafana**: Visualization dashboard for game statistics

## Quick Start

1. **Install the Factorio mod**:
   ```bash
   ./install-mod.sh
   ```

   or use the Factorio Mod portal (https://mods.factorio.com/mod/save-stats-every-tick)

2. **Configure the stats file path** in `docker-compose.yaml`:
   ```yaml
   volumes:
     - /path/to/your/factorio/script-output/stats_*.json:/opt/stats_default.json
   ```

3. **Start the monitoring stack**:
   ```bash
   docker-compose up -d
   ```

4. **Access services**:
   - Grafana: http://localhost:3000 (admin/admin)
   - Prometheus: http://localhost:9091
   - Factorio Exporter: http://localhost:9090

## Metrics Available

- Game ID and in-game time
- Kill statistics by item type
- Item production/consumption totals
- Fluid amounts by type
- Building counts by item type
- Electric production/consumption by source

## Configuration

- **Factorio stats path**: Update volume mount in `docker-compose.yaml`
- **Prometheus config**: Edit `monitoring/prometheus.yml`
- **Grafana dashboards**: Pre-configured in `monitoring/grafana/provisioning/`

## Architecture

```
Factorio Game → Mod (stats.json) → Prometheus Exporter → Prometheus → Grafana
```

The monitoring setup automatically updates every 30 seconds and provides persistent storage for historical analysis.