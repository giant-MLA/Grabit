FROM grafana/grafana:latest

# Auto-provision Prometheus datasource + the Grabit overview dashboard
COPY provisioning/  /etc/grafana/provisioning/
COPY dashboards/    /etc/grafana/dashboards/
