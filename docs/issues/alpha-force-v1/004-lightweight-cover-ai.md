# Issue 004: Implement lightweight Cover AI for Computer Opponents

## What to build

Upgrade Computer Opponents from simple behavior to lightweight Cover AI. Computer Opponents should seek useful nearby Half Cover, fire when they have a clear shot, reload while protected when possible, and reposition when they cannot shoot effectively.

This slice should preserve the complete Solo Mode match from Issue 003 while making Computer Opponents tactically more credible.

## Acceptance criteria

- [ ] Computer Opponents choose hostile Player Characters as targets.
- [ ] Computer Opponents prefer nearby Half Cover that can block shots from their current target.
- [ ] Computer Opponents fire when their current position has a clear Hitscan Shot.
- [ ] Computer Opponents reload when empty and prefer to reload while protected by Half Cover.
- [ ] Computer Opponents reposition when they cannot shoot effectively.
- [ ] AI behavior remains bounded and does not require advanced flanking, coordinated tactics, or prediction.

## Blocked by

- Issue 003
