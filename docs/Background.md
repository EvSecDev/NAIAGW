# Background

This document describes the concepts, designs, reasons, and details behind multi-hop VPN tunnels.

## Overview

When attempting to decouple a source identity from activity on a network, there are two main approaches.

### Chained VPN Tunnels

A chained VPN tunnel setup combines encrypted tunnels where the entrance and exit points of each tunnel ride directly over the untrusted network connection.

Each exit point is on each hop's node where the next hops entrance point is.

### Nested VPN Tunnels (what NAIAGW does)

A nested VPN tunnel setup combines encrypted tunnels where the entrance and exit points of each tunnel ride over the previous tunnels network connection.

## Diagrams

### Chained Tunnels

![diagram](chained.png "Chained Tunnel Diagram")

### Nested Tunnels

![diagram](nested.png "Nested Tunnel Diagram")
