# Background

This document describes the concepts, designs, reasons, and details behind multi-hop (multi-node) VPN tunnels.

## Overview

When attempting to decouple a source identity from activity on a network, there are two main approaches.

### Chained VPN Tunnels

A chained VPN tunnel setup combines encrypted tunnels where the entrance and exit points of each tunnel ride directly over the untrusted network connection.

Each exit point is on each node where the next node's entrance point is.

![diagram](chained.png "Chained Tunnel Diagram")

### Nested VPN Tunnels (what NAIAGW does)

A nested VPN tunnel setup combines encrypted tunnels where the entrance and exit points of each tunnel ride over the previous tunnels network connection.

![diagram](nested.png "Nested Tunnel Diagram")

## Manual Setup

### Nested

Below are the commands needed to setup a nested 2-node tunnel.

At minimum, this requires three Debian servers. Two acting as servers, and one as a client.

It also requires root access to all three.

Notes:

- `Pre-flight` sections should be run first across all nodes (As they require public key sharing between them).
- You will want 3 separate windows at once for setup and validation.
- The client uses `0.0.0.0/0` for `AllowedIPs` to route all client traffic through the tunnel. This also handles local routing for you, so without that `AllowedIPs` setting, routing into tun2 will have to be set up manually.

#### Global Variables (Set on all nodes)

```bash
WGServerPort="39452"

# Adjust as needed for the smallest MTU along the used network path
LocalOutboundMTU=1500

# Optional, but recommended.
# If the client is managed over SSH (or has any other local network connections)
ManagementNetwork="192.168.10.0/24" # Network used to SSH to client from

# 1st Hop
Node1PublicIP="192.168.20.10"

WGTun1Interface="node1"
WGTun1ServerIP="10.50.50.1"
WGTun1ClientIP="10.50.50.2"
WGTun1MTU=$((LocalOutboundMTU - 80))

# 2nd Hop
Node2PublicIP="192.168.20.20"

WGTun2Interface="node2"
WGTun2ServerIP="10.60.60.1"
WGTun2ClientIP="10.60.60.2"
WGTun2MTU=$((WGTun1MTU - 80))
```

#### Node 1 - Pre-flight

```bash
apt install nftables wireguard iproute2

LocalOutboundInterface="ens18"
sysctl net.ipv4.ip_forward=1
echo "net.ipv4.ip_forward=1" >/etc/sysctl.d/99-wireguard.conf

nft flush ruleset
nft add table inet nat
nft add 'chain inet nat postrouting { type nat hook postrouting priority 100 ; }'
nft add rule inet nat postrouting oifname "$LocalOutboundInterface" masquerade

Node1ServerPrivateKey=$(wg genkey | tee /etc/wireguard/privatekey)
Node1ServerPublicKey=$(wg pubkey <<<"$Node1ServerPrivateKey" | tee /etc/wireguard/publickey)
echo "Node1 Public Key (Variable 'Node1ServerPublicKey'): $Node1ServerPublicKey"
read -r -p "Enter Client Tun1 Public Key (Variable 'Hop1ClientPublicKey'): " Hop1ClientPublicKey
```

#### Node 2 - Pre-flight

```bash
apt install nftables wireguard iproute2

LocalOutboundInterface="ens18"
sysctl net.ipv4.ip_forward=1
echo "net.ipv4.ip_forward=1" >/etc/sysctl.d/99-wireguard.conf
nft flush ruleset
nft add table inet nat
nft add 'chain inet nat postrouting { type nat hook postrouting priority 100 ; }'
nft add rule inet nat postrouting oifname "$LocalOutboundInterface" masquerade

Node2ServerPrivateKey=$(wg genkey | tee /etc/wireguard/privatekey)
Node2ServerPublicKey=$(wg pubkey <<<"$Node2ServerPrivateKey" | tee /etc/wireguard/publickey)
echo "Node2 Public Key (Variable 'Node2ServerPublicKey'): $Node2ServerPublicKey"
read -r -p "Enter Client Tun2 Public Key (Variable 'Hop2ClientPublicKey'): " Hop2ClientPublicKey
```

#### Client - Pre-flight

```bash
apt install nftables wireguard iproute2 nmap-ncat

sysctl net.ipv4.ip_forward=1
echo "net.ipv4.ip_forward=1" >/etc/sysctl.d/99-wireguard.conf

nft add table inet nat
nft add 'chain inet nat postrouting { type nat hook postrouting priority 100 ; }'

LocalDefaultGatewayIP="192.168.20.1"
LocalOutboundIP="192.168.20.2"
LocalOutboundInterface="ens18"

Hop1ClientPrivateKey=$(wg genkey | tee /etc/wireguard/${WGTun1Interface}-privatekey)
Hop1ClientPublicKey=$(wg pubkey <<<"$Hop1ClientPrivateKey" | tee /etc/wireguard/${WGTun1Interface}-publickey)
echo "Client Tun1 Public Key (Variable 'Hop1ClientPublicKey'): $Hop1ClientPublicKey"

Hop2ClientPrivateKey=$(wg genkey | tee /etc/wireguard/${WGTun2Interface}-privatekey)
Hop2ClientPublicKey=$(wg pubkey <<<"$Hop2ClientPrivateKey" | tee /etc/wireguard/${WGTun2Interface}-publickey)
echo "Client Tun2 Public Key (Variable 'Hop2ClientPublicKey'): $Hop2ClientPublicKey"

# Very important: Set route for management (otherwise you will loose inbound network access to the client)
ip route add $ManagementNetwork via $LocalDefaultGatewayIP dev $LocalOutboundInterface
```

#### Node 1 - Wireguard Setup

```bash
cat >/etc/wireguard/${WGTun1Interface}.conf <<EOF
[Interface]
Address = $WGTun1ServerIP/24
ListenPort = $WGServerPort
PrivateKey = $Node1ServerPrivateKey
MTU = $WGTun1MTU
[Peer]
PublicKey = $Hop1ClientPublicKey
AllowedIPs = $WGTun1ClientIP/32
EOF

wg-quick up $WGTun1Interface
wg show $WGTun1Interface

# OPTIONAL: persist the tunnel and firewall rules
systemctl enable wg-quick@$WGTun1Interface
nft list ruleset >/etc/nftables.conf
systemctl enable nftables
```

#### Node 2 - Wireguard Setup

```bash

cat >/etc/wireguard/${WGTun2Interface}.conf <<EOF
[Interface]
Address = $WGTun2ServerIP/24
ListenPort = $WGServerPort
PrivateKey = $Node2ServerPrivateKey
MTU = $WGTun2MTU
[Peer]
PublicKey = $Hop2ClientPublicKey
AllowedIPs = $WGTun2ClientIP/32
EOF

wg-quick up $WGTun2Interface
wg show $WGTun2Interface

# OPTIONAL: persist the tunnel and firewall rules
systemctl enable wg-quick@$WGTun2Interface
nft list ruleset >/etc/nftables.conf
systemctl enable nftables
```

#### Client - Wireguard Setup

```bash
# Frist Hop Tunnel Setup

cat >/etc/wireguard/${WGTun1Interface}.conf <<EOF
[Interface]
Address = $WGTun1ClientIP/32
PrivateKey = $Hop1ClientPrivateKey
MTU = $WGTun1MTU
[Peer]
Endpoint = $Node1PublicIP:$WGServerPort
PublicKey = $Node1ServerPublicKey
PersistentKeepalive = 20
AllowedIPs = 0.0.0.0/0
EOF

ip route add $Node1PublicIP via $LocalDefaultGatewayIP dev $LocalOutboundInterface
nft add rule inet nat postrouting oifname $WGTun1Interface snat ip to $WGTun1ClientIP

wg-quick up $WGTun1Interface
wg show $WGTun1Interface

# Second Hop Tunnel Setup

cat >/etc/wireguard/${WGTun2Interface}.conf <<EOF
[Interface]
Address = $WGTun2ClientIP/32
PrivateKey = $Hop2ClientPrivateKey
MTU = $WGTun2MTU
[Peer]
Endpoint = $Node2PublicIP:$WGServerPort
PublicKey = $Node2ServerPublicKey
PersistentKeepalive = 30
AllowedIPs = 0.0.0.0/0
EOF

# Ensure packets get routed through correct tunnels
ip route add $Node2PublicIP dev $WGTun1Interface
nft add rule inet nat postrouting oifname $WGTun2Interface snat ip to $WGTun2ClientIP

# Activate wireguard interface
wg-quick up $WGTun2Interface
wg show $WGTun2Interface

# OPTIONAL: persist the tunnel and firewall rules
systemctl enable wg-quick@$WGTun1Interface
systemctl enable wg-quick@$WGTun2Interface
nft list ruleset >/etc/nftables.conf
systemctl enable nftables
```

Notes about routing:

- `wg show` has a field marked `fwmark` under its interface section. This is a 1:1 mapping with the Linux ip policy routing `fwmark` (from the `ip rule` command), so you can use it to map nodes to routing rules.

#### Validation

Simplified local packet routing diagrams

Client:

![diagram](nested-client-routing.png "Client Nested Tunnel Diagram")

Node 1:

![diagram](nested-node1-routing.png "Node1 Nested Tunnel Diagram")

Node 2:

![diagram](nested-node2-routing.png "Node2 Nested Tunnel Diagram")

Using tcpdump, you can validate the nesting and tunnels are functioning properly through 3 packet captures and a TCP test packet (with netcat).

On the Client

```bash
TestIP="172.25.3.5"                  # Random IP outside of all the subnets that client, node1/2 are in (Doesn't have to be real, just routable)
tcpdump -i any -nn -vvv port 55555 & # Backgrounded
ncat -w 1 -nvz $TestIP 55555

# Should see one packet leaving through the 2nd hop tunnel
#
# 12:31:06.789338 node2 Out IP
#     10.60.60.2.46700 > 172.25.3.5.55555: Flags [S]
```

On Node 1

```bash
tcpdump -i any -nn -vvv port 55555

# Should see no packets captured, but 2 received by filter (indicating the inner tunnel was forwarding correctly)
#
# 0 packets captured
# 2 packets received by filter
# 0 packets dropped by kernel
```

On Node 2

```bash
tcpdump -i any -nn -vvv port 55555

# Should see two packets, one arriving in on the node2 wireguard interface, and one leaving node2's public interface
#
# 15:27:15.247155 node2 In  IP
#     10.60.60.2.51896 > 172.25.3.5.55555: Flags [S]
# 15:27:15.247173 ens18 Out IP
#     <node2exitip>.51896 > 172.25.3.5.55555: Flags [S]
```

#### Client Tunnel Shutdown

Ordering is reversed of setup, to ensure nothing leaks from the wrong tunnel.

```bash
# Deactivate second hop wireguard interface
wg-quick down $WGTun2Interface

# Remove route and nat for second hop
ip route del $Node2PublicIP dev $WGTun1Interface
nft delete rule inet nat postrouting oifname $WGTun2Interface snat ip to $WGTun2ClientIP

# Deactivate first hop wireguard interface
wg-quick down $WGTun1Interface

# Remove route and nat for first hop
ip route del $Node1PublicIP via $LocalDefaultGatewayIP dev $LocalOutboundInterface
nft delete rule inet nat postrouting oifname $WGTun1Interface snat ip to $WGTun1ClientIP
```
