# Install and operate

The tracker is one program: the server, its web interface and its SQLite database. A release holds a container image
for Linux amd64 and arm64, the same program as a plain binary, and an install script.

## Install with Docker

You need a 64-bit Linux machine with Docker and the Compose plugin. Run in a terminal, as a user who may use Docker,
or with `sudo`:

```sh
curl -fsSL https://github.com/bdumitrua/application-tracker/releases/latest/download/install.sh | sh
```

The script checks the machine and asks (in Russian):

1. **The folder**, `~/application-tracker` by default.
2. **How you will open the tracker:**
   - by a **domain over HTTPS**: the domain must point to the machine and ports 80 and 443 must be free, Caddy gets
     the certificate. Behind a router, forward both ports to the machine;
   - by an **address in a private network** (home network, Tailscale, WireGuard), over plain HTTP. The port is
     published on that address only, so other networks cannot reach it. Reserve a home network address for the
     machine in the router: the tracker stops answering when the address changes.
3. **The email** of the first account. The tracker sends no emails, it is only a login.

The browser sends the session cookie of the tracker to every port of the same host name. When programs that you do not
trust answer on other ports of the machine, give the tracker a name of its own.

It then downloads the image, starts the tracker and prints the address and a generated password, once. The script does
not install Docker and does not touch the firewall.

The folder holds:

| File | What it is |
|---|---|
| `compose.yaml` | the containers; your own changes to it survive an upgrade |
| `tracker.env` | Telegram settings, see [Telegram](telegram.md) |
| `data/` | everything the tracker stores: the database, uploaded files, Telegram sessions |
| `tracker` | runs a command of the tracker, see [Commands](#commands) |
| `Caddyfile` | only with a domain |

### From a checkout

`make install` builds the image from the sources and runs the same script with it.

## Upgrade

Run the install script again: it suggests the folder of the installed tracker. It downloads the new image, changes the
image line in `compose.yaml` and restarts the tracker; the data, the passwords and `tracker.env` stay. Make a backup
first: a new version may change the database, and an older one refuses to open it afterwards. The script leaves your
`Caddyfile` as it is.

With a checkout of the repository, `make update` does both: the backup, then the latest release.

## Backups

`data/` of a stopped tracker is a complete backup. In the folder of the tracker:

```sh
docker compose stop
(umask 077; tar -czf "tracker-$(date +%F).tar.gz" data tracker.env)    # only you may read the archive
docker compose start
```

With a checkout of the repository, `make backup` does the same and puts the archive into `backups/` there, with
`compose.yaml` in it. It never deletes old archives.

To restore, stop the tracker, move its `data` folder away, unpack the archive in the folder and start it again. The
archive holds Telegram sessions and tokens: keep it as carefully as a password.

## Commands

```sh
./tracker user list
./tracker user create you@example.com        # asks for a password; --generate makes one up
./tracker user password you@example.com
./tracker user email you@example.com new@example.com
./tracker telegram login you@example.com
./tracker reindex                            # builds the search index again
docker compose logs -f tracker
docker compose restart
```

Every account sees only its own data.

## When it does not open

- **After a reboot, with a Tailscale or WireGuard address.** Docker may start before the network of the address is up and
  then cannot publish the port. Run `docker compose up -d` in the folder of the tracker. To let Docker publish a port on
  an address that comes later, set `net.ipv4.ip_nonlocal_bind=1` in a file of `/etc/sysctl.d/`.
- **«Слишком много попыток, попробуйте через минуту».** The tracker counts sign-ins by the address of the client. Docker
  may hand over clients that come by IPv6 with one common address, and then they share the limit.

## Without Docker

Take `tracker-linux-<arch>.tar.gz` from the [releases page](https://github.com/bdumitrua/application-tracker/releases):
the program needs nothing else.

```sh
./tracker user create you@example.com --data ./data
./tracker serve --data ./data
```

It answers on `http://127.0.0.1:8080`. The settings are flags and environment variables:

| Flag | Variable | Meaning | Default |
|---|---|---|---|
| `--data` | `TRACKER_DATA` | the data folder | `data` in the current folder |
| `--listen` | `TRACKER_LISTEN` | address and port | `127.0.0.1:8080` |
| | `TRACKER_PUBLIC_URL` | the address people open in the browser, scheme and port included | the listen address |
| | `TRACKER_TRUSTED_PROXIES` | addresses or subnets of proxies in front, separated by commas | none |
| | `TRACKER_TELEGRAM_BOT_TOKEN` | the bot that sends reminders | none |
| | `TRACKER_TELEGRAM_API_ID`, `TRACKER_TELEGRAM_API_HASH` | the Telegram application for mailings | none |

Links in Telegram messages start with `TRACKER_PUBLIC_URL`. With `https://` in it the session cookie works only over
HTTPS, so do not set it for a tracker opened over plain HTTP.

A service for systemd, `/etc/systemd/system/tracker.service`:

```ini
[Unit]
Description=Application tracker
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/tracker serve
Environment=TRACKER_DATA=/var/lib/tracker
Environment=TRACKER_PUBLIC_URL=http://127.0.0.1:8080
DynamicUser=yes
User=tracker
StateDirectory=tracker
StateDirectoryMode=0700
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

The service runs as a user of its own, and the files in its data folder must belong to that user, so commands run the
same way:

```sh
sudo systemd-run --pty --wait --collect -p DynamicUser=yes -p User=tracker -p StateDirectory=tracker \
  /usr/local/bin/tracker user create you@example.com --data /var/lib/tracker
```

Behind your own proxy, name it in `TRACKER_TRUSTED_PROXIES` and set `TRACKER_PUBLIC_URL` to the address in the browser.
Without the first one all clients share the sign-in limits, because they come from the address of the proxy. The proxy must
add the client to `X-Forwarded-For` and let through requests of 25 MB: files are up to 20 MB.
