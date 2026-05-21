# pacexplorer Deployment

`pacexplorer` should sit behind HTTPS reverse proxy in production. Keep the app
bound to `127.0.0.1:9709` and expose only the proxy endpoint publicly.

## Install

```bash
sudo install -m 0755 pacexplorer /usr/local/bin/pacexplorer
sudo useradd --system --home /var/lib/pacexplorer --shell /usr/sbin/nologin pacexplorer
sudo mkdir -p /var/lib/pacexplorer /etc/pingancoin
sudo chown -R pacexplorer:pacexplorer /var/lib/pacexplorer
sudo cp deploy/pacexplorer-mainnet.env.example /etc/pingancoin/pacexplorer-mainnet.env
sudo cp config/labels.example.json /etc/pingancoin/pacexplorer-labels.json
sudo install -m 0644 deploy/systemd/pacexplorer-mainnet.service /etc/systemd/system/pacexplorer-mainnet.service
sudo systemctl daemon-reload
sudo systemctl enable --now pacexplorer-mainnet
```

## Verify

```bash
curl -s http://127.0.0.1:9709/healthz
systemctl status pacexplorer-mainnet
```
