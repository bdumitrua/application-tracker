# Install (INST)
One script puts a running instance on a Linux machine with Docker; the same
binary runs without Docker.

## Criteria
INST-1 install script → asks for the folder, how the tracker is opened (a domain over HTTPS, or an address in a private network), the port and the email; starts it, prints the address and a generated password once
INST-2 run again on an existing install → the new version starts, data and passwords stay, no second first account; the script suggests the folder of the installed tracker
INST-3 no Docker, a busy port, a malformed email → a clear message, no half-made install left behind
INST-4 `tracker serve --data <dir>` without Docker → the whole app from one file and one data folder
INST-5 restart → data, sessions and planned sends survive; missed ones follow MAIL-16 and are never sent later
INST-6 [manual] domain mode → Caddy gets a certificate and passes the client address on; a release holds the script, the image and the binaries
INST-7 a command started together with the server on one folder → both work, the migrations run once; data of a newer version → «данные созданы более новой версией трекера…», nothing changes
INST-8 `make backup` → the tracker stops, `backups/tracker-<time>.tar.gz` (owner only) holds the data and settings, the tracker runs again, after a failure too; a stopped one stays stopped. `make update` [manual] → the backup, then the latest release

## Why
2026-12-23 the script is modeled on the installer of another project of the owner, under MIT here (owner)
2026-12-23 the image is downloaded before any file is written, so a failed download changes nothing (INST-3)
2026-12-23 domain mode trusts every private address as a proxy: the tracker publishes no port there, only Caddy reaches it

## Code
deploy/install.sh, deploy/install_test.go, Dockerfile, .github/workflows/release.yml (fills in the version)
