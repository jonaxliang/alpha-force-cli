# ADR 0001: Use Go and Bubble Tea for the LAN TUI Game

## Status

Accepted

## Context

The first version is a terminal-based top-down semi-real-time tactical shooter. It supports Solo Mode and Online Room Mode. Online Room Mode targets LAN direct connection, with the Host Player running the room and participating in the match.

The game needs a responsive TUI, keyboard and optional mouse input, deterministic simulation ticks, and simple local networking.

## Decision

Use Go with Bubble Tea as the primary technology stack.

## Consequences

Go provides a straightforward path to a single distributable binary and built-in networking primitives for LAN host/client communication. Bubble Tea provides a mature terminal UI event loop and supports keyboard and mouse-oriented input patterns needed by the game.

This choice favors fast implementation and distribution over the lower-level control of Rust/Ratatui or the package ecosystem familiarity of Node.js/Ink.
