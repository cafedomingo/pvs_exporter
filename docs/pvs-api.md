# The PVS local API, as pvs_exporter uses it

SunStrong documents the API in [pypvs's LocalAPI.md](https://github.com/SunStrong-Management/pypvs/blob/main/doc/LocalAPI.md), with every variable in its [PVS5](https://github.com/SunStrong-Management/pypvs/blob/main/doc/varserver-variables-public-pvs5.csv) and [PVS6](https://github.com/SunStrong-Management/pypvs/blob/main/doc/varserver-variables-public-pvs6.csv) lists. This page covers the part the exporter uses, and how the PVS behaves where those documents are silent.

## Requests

The PVS serves HTTPS on its LAN address with a self-signed certificate.

**Login.** `GET /auth?login` with HTTP Basic auth, user `ssm_owner`. The default password is the last 5 characters of the PVS serial number. The PVS answers with a `session` cookie, Secure and HttpOnly, for later requests. Without a session it answers 400 (errorcode `0x0100`); with a session it does not know, 401 (errorcode `0x0012`), so a 401 means log in again.

**Serial number.** `/sys/info/serialnum` reads without a session, so the default password can be derived before logging in.

**Reads.** `POST /vars` with a form body, not URL-encoded, since names are paths:

- `name=/sys/info/uptime,/sys/info/sw_rev&fmt=obj` reads the named variables.
- `match=/sys/devices/&fmt=obj` reads every variable whose name contains the prefix.

With `fmt=obj` the answer is one flat JSON object of name to value, and every value is a string, numbers included. An unknown name anywhere in a `name=` list, or a `match=` that finds nothing, fails the whole request with 400. Unset variables read as `TBD`, `N/A` or an empty string.

**Writes.** `POST /vars` with `set=/sys/telemetryws/enable=1&fmt=obj` sets a variable and answers with it.

## Gateway variables

The exporter reads [`CoreVars`](../internal/metrics/gateway.go) together every 30 seconds; each exists on both models. It reads [`ExtraVars`](../internal/metrics/gateway.go) every 5 minutes, and whenever `/sys/info/sys_type` changes: they change rarely, and which exist depends on the model and system type. A name the PVS lacks fails the whole batch.

## Devices

One `match=/sys/devices/` returns every device as `/sys/devices/<kind>/<index>/<param>`, with kinds `inverter`, `meter`, `ess` and `transfer_switch`. Each device has a serial number `sn`, a model `prodMdlNm`, and `msmtEps`, the time of its measurement (e.g. `2026-10-14T08:25:00Z`). The PVS measures every device at once, every 5 minutes, so all devices carry the same `msmtEps` and reading more often returns the same measurement. The exporter reads devices every minute so a new measurement shows within one. Until the PVS lists a device, for example right after a reboot, the match answers 400. Shortly after a reboot it can also list a meter without `msmtEps` whose readings, lifetime energy included, are all 0; the exporter skips a device whose `msmtEps` is missing or not a time.

[`deviceFields`](../internal/metrics/metrics.go) maps each numeric param the exporter reads to its metric, and `deviceInfo` each string param to a label, scaling the PVS's kW, kVA, kvar and kWh; the rest are in V, A, Hz, °C or 0-1.

## Live data

`ws://<host>:9002` serves the live data with no authentication, once `/sys/telemetryws/enable` is set to 1. A PVS5 has no such variable and answers 400. The PVS sends one text frame a second, and over a 6-hour test no pings, fragmented frames or close frames:

```json
{"notification": "power", "params": {"time": 1790000000, "soc": 0.5, "pv_p": 2.5, "net_p": -1.2, "site_load_p": 0.8, "ess_p": -0.5, "pv_en": 12000.5, "net_en": 3000.25, "site_load_en": 9500.75, "ess_en": -500.0}}
```

`time` is Unix seconds, `soc` is 0-1, the `_p` params are kW and the `_en` params kWh. `net` is positive while importing and `ess` positive while discharging. `backupTimeRemaining` and `midstate` are not in the frames; they are read with the gateway variables.
