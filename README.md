# Non-Attributable Internet Access Gateway (NAIAGW)

## Overview

This program is a CLI utility designed to manage two nested VPN tunnels to decouple identity from destination.

It manages a Linux system to setup and monitor routes, firewall rules, and Wireguard tunnels.

For more information about this concept, please see `docs/Background.md`.

**Warning**:

This program is *currently* bespoke and will likely not work for you.

## Usage

This repository provides no compiled binary.

If you wish to try it, clone the repository and run the build script (it is hardcoded for Linux/AMD64).

## Providers

A provider is the term used to describe the remote servers (or nodes) that this program sets up tunnels through.
