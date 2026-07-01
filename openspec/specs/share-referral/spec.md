# share-referral Specification

## Purpose
TBD - created by archiving change add-share-referral. Update Purpose after archive.
## Requirements
### Requirement: 邀请奖励

The system SHALL grant 2 special-pouch quota to both inviter and invitee when the invitee completes first login with a valid `invite_code` and binds a phone number.

#### Scenario: valid invite

- GIVEN user A's `invite_code` is `ABC123`
- WHEN user B registers with `invite_code=ABC123` and binds phone
- THEN both A and B receive `+2` to `free_quota`
- AND a `ShareLog{kind:"invite_reward", target_id:B.id}` is recorded

#### Scenario: idempotent reward

- GIVEN the reward for invitee B has already been granted
- WHEN the same invite event is replayed
- THEN no additional quota is granted

### Requirement: 邀请防刷

The system SHALL count at most 5 valid invites per (IP, device) per 24 hours.

#### Scenario: exceeded IP invite quota

- GIVEN IP `1.2.3.4` has 5 valid invites in 24h
- WHEN a 6th invite from the same IP attempts to register with a code
- THEN the invite is recorded but no reward is granted to either party

### Requirement: 分享回调解锁

The system SHALL issue a `share_token` (valid until end of day) when a share callback for a pouch is received, enabling re-open of a daily pouch.

#### Scenario: share unlocks reopen

- GIVEN a user has opened today's daily pouch
- WHEN the user shares and the callback reaches the server
- THEN a `share_token` is issued
- AND the user can call `/pouch/:id/reopen` with that token until 24:00

