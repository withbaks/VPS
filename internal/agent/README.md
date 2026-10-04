# VPS agent

The agent reconciles desired deploys from the control plane onto a single host:

1. Heartbeats to `/v1/agent/heartbeat`
2. Claims jobs from `/v1/agent/jobs/next`
3. Builds with Docker BuildKit, pushes to a local registry (`127.0.0.1:43125`)
4. Runs the container with `--restart unless-stopped`, env vars, and health checks
5. Publishes `http://<slug>.localhost:<proxyPort>` via Caddy (`auto_https off` in local/dev)

Work directory defaults to `/tmp/baks-agent`.
