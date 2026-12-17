### Fixed
- **Tunnel enable reports a blocked network instead of a 60-second
  timeout.** On a machine whose firewall or security group blocks outbound
  7844 (the port the connector registers on), enabling the tunnel used to
  spawn `cloudflared`, hand it a URL that could never serve, and fail only
  after the health-check budget with `WaitForHealth: … did not answer`.
  `tunnel.Enable` now probes Cloudflare's edge endpoints (region1/region2,
  TCP 7844) first and refuses with an actionable sentence: *"Cloudflare
  Tunnel cannot connect from this machine: outbound port 7844 to
  Cloudflare's edge is blocked. Allow TCP and UDP 7844 in the firewall or
  security group, then try again."* No connector is spawned when the port is
  blocked, so no half-started tunnel is left behind. Unit-tested with a
  stubbed dialer (`TestProbeEdge`).
