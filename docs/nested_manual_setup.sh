#!/bin/bash

# Example addresses
WGServerPort="39452"

LocalDefaultGatewayIP="192.168.10.1"
LocalOutboundIP="192.168.10.10"
LocalOutboundInterface="ens18"
LocalOutboundMTU=$(ip link show "$LocalOutboundInterface" | awk '/mtu/ {print $5}')

# 1st Hop - Client Tunnel Settings
Hop1EntranceIP="192.168.20.10"
Hop1ClientPrivateKey=$(wg genkey)
Hop1ClientPublicKey=$(wg pubkey <<<"$Hop1ClientPrivateKey")

WGTun1Interface="node1"
WGTun1ClientIP="10.50.50.2"
WGTun1MTU=$((LocalOutboundMTU - 80))

# 2nd Hop - Client Tunnel Settings
Hop2EntranceIP="192.168.20.20"
Hop2ClientPrivateKey=$(wg genkey)
Hop2ClientPublicKey=$(wg pubkey <<<"$Hop2ClientPrivateKey")

WGTun2Interface="node2"
WGTun2ClientIP="10.60.60.2"
WGTun2MTU=$((WGTun1MTU - 80))

# 1st Hop Tunnel Setup
cat >/etc/wireguard/${WGTun1Interface}.conf <<EOF
[Interface]
Address = $WGTun1ClientIP
PrivateKey = $Hop1ClientPrivateKey
MTU = $WGTun1MTU
[Peer]
Endpoint = $Hop1EntranceIP:$WGServerPort
PublicKey = %s
PersistentKeepalive = 30
AllowedIPs = 0.0.0.0/0
EOF

# Ensures 1st node tunnel doesn't get routed through 2nd node tunnel
ip route add $Hop1EntranceIP via $LocalDefaultGatewayIP dev $LocalOutboundInterface

wg-quick up $WGTun1Interface

# Second Hop Tunnel Setup
cat >/etc/wireguard/${WGTun2Interface}.conf <<EOF
[Interface]
Address = $WGTun2ClientIP
PrivateKey = $Hop2ClientPrivateKey
MTU = $WGTun2MTU
[Peer]
Endpoint = $Hop2EntranceIP:$WGServerPort
PublicKey = %s
PersistentKeepalive = 30
AllowedIPs = 0.0.0.0/0
EOF

# Add postrouting rule to source-nat traffic going out inner tunnel (2nd node tunnel)
nft add rule inet nat postrouting oifname $WGTun2Interface snat ip to $WGTun2ClientIP

wg-quick up $WGTun2Interface
