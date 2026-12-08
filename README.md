<p align="center"><img src="https://jond-ie.github.io/repo/assets/sieve.png" width="96" alt=""></p>

<h1 align="center">Sieve</h1>

<p align="center">
  <b>A per-app firewall, a DNS ad blocker and a per-app VPN for jailbroken iPhones.</b><br>
  iOS 15–27 · Rootless and RootHide · public beta
</p>

<p align="center">
  <a href="https://jond-ie.github.io/repo/depictions/com.johndie.sieve.html"><img src="https://img.shields.io/badge/Details-Sieve-blue" alt="Details"></a>
  <a href="https://jond-ie.github.io/repo/"><img src="https://img.shields.io/badge/Install-Jond__ie%20repo-blue" alt="Install from the Jond_ie repo"></a>
</p>

<p align="center">
  <img src="screenshots/firewall.png" width="200" alt="Firewall: Books blocked on Wi-Fi and cellular, App Store on cellular only">
  <img src="screenshots/activity.png" width="200" alt="Activity: blocked lookups and the blocklists that matched them">
  <img src="screenshots/vpn.png" width="200" alt="VPN connected, with a Tor proxy and recent connections">
</p>

This repo is for issues and for the source Sieve has to publish. The app itself is closed source.

## Install

1. Add **https://jond-ie.github.io/repo/** to Sileo or Zebra.
2. Install **Sieve**. It needs nothing else.
3. Open Sieve from the Home Screen. Firewall, DNS Protection and the VPN all start off.

## Features

- **Firewall:** turn off Wi-Fi, cellular or both for any app. Rules for all apps can block apps in the background, while the phone is locked, or new apps until you allow them. Rules are applied with the kernel's own network policies (NECP), so nothing runs per connection.
- **DNS:** the phone's resolver points at a DNS service on the iPhone that blocks names from Rethink DNS blocklists stored locally. Other lookups go to Cloudflare and Quad9 over HTTPS, or to a server you choose.
- **VPN:** a tunnel on the iPhone sends each app direct, through a SOCKS5 or HTTP proxy, WireGuard or Tor, or blocks it. IPv4 and IPv6. Tor bridges (obfs4, WebTunnel, meek) are built in.
- **Activity:** every DNS lookup and connection, by app.

If the firewall or DNS service stops, every app is allowed again and the phone goes back to the network's own DNS. Removing the package takes the rules, the DNS change and the tunnel with it.

## Tested on

| Device | iOS | Jailbreak |
|---|---|---|
| iPhone XR | 16.0.3 | Dopamine (Rootless) |
| vphone | 18.6.2, 26.6.2, 27.0.1 | RootHide |

I haven't tested iOS 15 or 17, or a real phone on iOS 18, 26 or 27. If you try Sieve on one, please fill in [Works on my iPhone](../../issues/new/choose), whether it worked or not.

## Report a problem

[Open an issue](../../issues/new/choose) with your device, iOS version, jailbreak and Sieve version (Settings → About in the app). For a crash, attach the log from Settings → Privacy & Security → Analytics & Improvements → Analytics Data.

For questions, or if you're not sure it's a bug, ask in #help on the [Discord](https://discord.gg/PGwp7q2xW2).

## Licence and credits

Sieve is free for personal use. All rights reserved: don't resell or redistribute it. The parts below keep their own licences, and every licence text ships in the app (Settings → Credits & Licences).

- Based on **Rethink DNS + Firewall** by **Celzero** ([celzero/rethink-app](https://github.com/celzero/rethink-app), Apache 2.0). Sieve isn't made by or affiliated with Celzero.
- Blocklists from **Rethink DNS** ([serverless-dns/blocklists](https://github.com/serverless-dns/blocklists)), compiled from OISD, HaGeZi, AdGuard, 1Hosts, StevenBlack and others. Each phone downloads them from Rethink DNS; Sieve doesn't ship them.
- **[mpl/](mpl/)** holds the source of the Mozilla Public License 2.0 parts: `stamp/stamp.go` (adapted from Celzero's firestack) and Celzero's **gotrie**, unchanged.
- AdGuard **dnsproxy**, Google **gVisor**, **wireguard-go**, **Tor** and **lyrebird** by the Tor Project, **OpenSSL** and **libevent**.

Sieve by Jond_ie ([@Jond_ie](https://x.com/Jond_ie)).
