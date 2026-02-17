# Non-Attributable Internet Access Gateway (NAIAGW)

Pronounced `nigh ah gateway` (`/naɪ.ə ˈɡeɪt.weɪ/`)

## Overview

This program is a CLI utility designed to manage two nested VPN tunnels to decouple identity from destination.

It manages a Linux system to setup and monitor routes, firewall rules, and Wireguard tunnels.

For more information about this concept, please see `docs/Background.md`.

**Warning**:

This program is *currently* bespoke and will likely not work for you.

As it is bespoke, test coverage is very low and is likely to stay that way.

## Usage

This repository provides no compiled binary.

If you wish to try it, clone the repository and run the build script (it is hardcoded for Linux/AMD64).

## Providers

Provider is the term used to describe the remote servers (or nodes) that this program sets up tunnels through.

A provider can be a third party service that offers a public API to register with and retrieve nodes.
Or, a provider can be a self-managed node or nodes.

## Transports

Transport is the term used to describe the tunneling protocol that one or more providers will leverage.

An example of a transport is Wireguard, or OpenVPN.
