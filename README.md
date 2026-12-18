# Contoso Edge Gateway

PSM demonstration code. Contoso is fictitious; this repository exists so Product Security Manager (PSM) can read its tags, lock file, security folder, and alerts in a demo. It holds no secrets and is not used in production.

An HTTP/2 gateway that runs at customers' sites in front of the Contoso Payments API, on A. Datum hardware.

```
go build
./edge-gateway --listen :8443
```

Dependencies are pinned in `go.mod` and `go.sum`.

## Configuration

`PAYMENTS_API_URL` names the Payments API (default `http://localhost:5080`).
