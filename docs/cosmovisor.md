# Cosmovisor Setup

[Cosmovisor](https://docs.cosmos.network/main/build/tooling/cosmovisor) is a process manager for Cosmos SDK-based nodes that handles automatic binary upgrades.

## Install Cosmovisor

### Build from Source

```sh
cd ${HOME}
git clone https://github.com/cosmos/cosmos-sdk && cd cosmos-sdk/tools/cosmovisor/
make
sudo cp cosmovisor /usr/local/bin
```

### Verify Installation

```sh
cosmovisor version
```

## Configure Cosmovisor

### Single Node

Create the required directory structure and copy the `nobled` binary into the Cosmovisor genesis folder:

```sh
mkdir -p ${HOME}/.noble/cosmovisor/genesis/bin
cp $(which nobled) ${HOME}/.noble/cosmovisor/genesis/bin
```

### Multi-Node Setup

For multi-node setups, install Cosmovisor to your local bin and copy the binary per node home:

```sh
mkdir -p ${HOME}/.local/bin
cp cosmovisor ${HOME}/.local/bin

# Verify the binary is present
ls ${HOME}/.local/bin

# Copy nobled binary to the cosmovisor genesis directory for each node
cp $(which nobled) ${HOME}/.noble/cosmovisor/genesis/bin
```

## Systemd Service

Create a systemd service file at `/etc/systemd/system/nobled.service`:

```ini
[Unit]
Description=Noble Node
After=network-online.target

[Service]
User=<USER>
Group=<GROUP>
ExecStart=/usr/local/bin/cosmovisor run start
Restart=always
RestartSec=3
LimitNOFILE=4096
Environment="DAEMON_NAME=nobled"
Environment="DAEMON_HOME=${HOME}/.noble"
Environment="DAEMON_ALLOW_DOWNLOAD_BINARIES=false"
Environment="DAEMON_RESTART_AFTER_UPGRADE=true"
Environment="DAEMON_LOG_BUFFER_SIZE=512"
Environment="UNSAFE_SKIP_BACKUP=true"

[Install]
WantedBy=multi-user.target
```

Replace `<USER>` and `<GROUP>` with the user and group that will run the node.

## Start the Service

```sh
systemctl daemon-reload
systemctl enable nobled
systemctl start nobled

# Follow logs
journalctl -u nobled -f
```
