# hvm-framework

Standalone HashBurst Virtual Machine runtime in Go.

Minimal service for deploying and querying HBT-20 and HBT-721 contracts.
No external dependencies — uses only Go stdlib.

Designed to run alongside the hashburst/blockchain production node.

## Build

```bash
go build -o hashburst-hvm main.go
./hashburst-hvm
# Listening on 0.0.0.0:8181
```

## Environment Variables

```
HVM_PORT=8181   # default listen port
```

## API

```
GET  /health                    Health check
GET  /api/contracts             List all contracts
POST /api/contracts             Deploy HBT-20 or HBT-721
GET  /api/contracts/<address>   Get contract by address
```

### Deploy HBT-20

```bash
curl -X POST http://localhost:8181/api/contracts \
  -H "Content-Type: application/json" \
  -d '{"type":"HBT-20","owner":"0xAddr","name":"MyToken","symbol":"MTK"}'
```

### Deploy HBT-721

```bash
curl -X POST http://localhost:8181/api/contracts \
  -H "Content-Type: application/json" \
  -d '{"type":"HBT-721","owner":"0xAddr","name":"MyNFT","symbol":"NFT"}'
```

## nginx Integration

```nginx
location /hvm/ {
    proxy_pass http://127.0.0.1:8181/;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_read_timeout 60s;
}
```

## systemd Integration

```ini
[Unit]
Description=HashBurst HVM Framework
After=network.target hashburst-node.service

[Service]
Type=simple
ExecStart=/usr/local/bin/hashburst-hvm
Restart=always
RestartSec=5
Environment=HVM_PORT=8181

[Install]
WantedBy=multi-user.target
```
