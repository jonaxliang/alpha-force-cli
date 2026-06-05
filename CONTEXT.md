# Context Glossary

## Game Mode

A Game Mode defines how a match is started and who controls combatants.

The first version starts from an interactive TUI menu instead of requiring separate command-line subcommands for each mode.

## Local Settings

Local Settings store user preferences such as nickname, default port, and mouse input preference. They are stored in the operating system user configuration directory. The default network port is 7777.

## Semi-Real-Time

Semi-Real-Time means the match advances on fixed simulation ticks while accepting continuous movement and shooting input. Matches do not support pausing in either Solo Mode or Online Room Mode.

## Solo Mode

Solo Mode is an offline mode where one local player fights computer-controlled opponents.

## Online Room Mode

Online Room Mode is a multiplayer mode where a host creates a room, then other players join by entering the host server IP.

Online Room Mode supports up to 8 human Players in a match.

Online Room Mode targets LAN direct connection for the first version.

If a non-Host Player disconnects during a match, their character remains in place for 5 seconds and is eliminated if they do not reconnect. If the Host disconnects, the room ends.

## Host

A Host is the player process that creates an online room and accepts joining players.

## Host Player

A Host Player is a Host who also participates in the match as a Player.

## Lobby

The Lobby is the waiting state after a Host creates an online room and before the match starts. Joining Players can enter by server IP, and the Host Player starts the match manually.

## Player

A Player is a human-controlled participant in a match.

Players are identified in the UI by their chosen nickname.

Player nicknames are shown above their map position and are limited to 8 visible characters in the first version.

## Player Character

A Player Character is the single combatant controlled by one Player in Online Room Mode.

## Aim Direction

Aim Direction is the direction a Player Character is facing for shooting. It can be controlled by mouse direction when available and adjusted with keyboard controls such as Q and E.

## Fire Input

Fire Input is the command that makes a Player Character shoot in their current Aim Direction. Keyboard fire input is the primary path, with mouse left click as an optional enhancement when supported.

## Hitscan Shot

A Hitscan Shot resolves immediately along the current Aim Direction, hitting the first combatant, Wall, or Half Cover on that line. The UI may show a short-lived tracer for feedback.

## Basic Rifle

The Basic Rifle is the first-version weapon. It has fixed damage, a magazine, reload time, and a firing cooldown.

## Base Combat Stats

Player Characters and Computer Opponents start with 100 health. The Basic Rifle deals 25 damage per shot, has an 8-round magazine, a 0.4-second firing cooldown, and a 1.5-second reload time.

## Computer Opponent

A Computer Opponent is a combatant controlled by local game AI.

Computer Opponents have visible names and use a distinct UI style from Players.

Computer Opponent names are shown above their map position and are limited to 8 visible characters in the first version.

## Computer Opponent Count

A match creates Computer Opponents based on human Player count: at least 2, normally 2 per Player, and no more than 12.

## Cover AI

Cover AI lets a Computer Opponent seek nearby Half Cover, fire when it has a clear shot, reload while protected, and reposition when it cannot shoot effectively.

## PvPvE

PvPvE is a match structure where human Players can fight each other while Computer Opponents are also present in the same match.

## Free-For-All PvPvE

Free-For-All PvPvE means every Player is hostile to every other Player, and Computer Opponents are hostile to all Players.

## Elimination

Elimination occurs when a combatant's health reaches zero. Eliminated combatants cannot act again in the current match.

## Match Victory

In Online Room Mode, the last surviving Player wins. If all Players are eliminated by Computer Opponents, the Computer Opponents win. In Solo Mode, the Player wins by eliminating all Computer Opponents and loses if eliminated.

## Wall

A Wall is a map tile that blocks movement, bullets, and line of sight.

## Cover

Cover is a map tile or object that provides tactical protection from bullets.

Half Cover is a Cover object that blocks bullets but does not block line of sight. Combatants cannot move through Half Cover.

## Preset Map

The first version uses one predefined top-down map with fixed walls, Half Cover, and spawn points.

## Map Visibility

The first version shows the full map to all Players. Walls still block bullets and AI line of sight.

## Match HUD

The Match HUD shows the map and a right-side status panel. The map shows combatants, nicknames, walls, Half Cover, and shot tracers. The status panel shows the local Player's health, ammunition or reload state, surviving Players, Computer Opponent count, and connection status.

The status panel includes a short event log with the 5 most recent match events.

## Minimum Terminal Size

The first version requires at least 100x32 terminal cells. Smaller terminals show a message asking the user to resize.

## First-Version Acceptance

The first version is accepted when Solo Mode can complete a full match and a two-player LAN Online Room Mode match can complete a full match. The tested flow must include movement, aiming, shooting, reloading, Computer Opponents, health changes, elimination, and Match Victory.
