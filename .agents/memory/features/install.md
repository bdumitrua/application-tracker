# Install (INST)
One script puts a running instance on a Linux machine with Docker; the same
binary runs without Docker.

## Criteria
INST-1 install script → asks for the folder, how the tracker is opened (a domain over HTTPS, or an address in a private network), the port and the email; starts it, prints the address and a generated password once
INST-2 run again on an existing install → the new version starts, data and passwords stay, no second first account
INST-3 no Docker, a busy port, a malformed email → a clear message, no half-made install left behind
INST-4 `tracker serve --data <dir>` without Docker → the whole app from one file and one data folder
INST-5 restart → data, sessions and planned sends survive; missed ones follow MAIL-16 and are never sent later
