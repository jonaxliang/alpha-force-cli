# ADR 0002: Use Host-Authoritative Networking

## Status

Accepted

## Context

Online Room Mode lets a Host Player create a LAN room while also participating in the match. Up to 8 Players can join by entering the host server IP. The match uses fixed simulation ticks, Hitscan Shots, Computer Opponents, and Free-For-All PvPvE rules.

## Decision

Use a host-authoritative model. Clients send player inputs to the Host. The Host owns simulation ticks, movement validation, AI behavior, shot resolution, health changes, elimination, and Match Victory. The Host broadcasts world state snapshots to clients.

## Consequences

This keeps game rules consistent across clients and makes AI and combat resolution easier to reason about. It also reduces cheating compared with client-authoritative hit detection.

Clients may experience a small amount of input latency, but LAN direct connection keeps this acceptable for the first version.
