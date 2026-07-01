# pouch-daily Specification

## Purpose
TBD - created by archiving change add-daily-pouch. Update Purpose after archive.
## Requirements
### Requirement: 每日生成

The system SHALL generate exactly one daily pouch per user per calendar day at 00:05 local time, in `pending` status.

#### Scenario: midnight generation

- GIVEN user A with preference tags `[life_hack, finance_event]`
- WHEN the daily cron runs at 00:05
- THEN user A has exactly one `Pouch{kind:"daily", status:"pending"}` for today

### Requirement: 当日有效

The system SHALL archive yesterday's daily pouch at 00:00.

#### Scenario: rollover

- GIVEN user A has a daily pouch from 2026-06-30 in `opened` status
- WHEN the rollover cron runs at 2026-07-01 00:00
- THEN that pouch's status becomes `archived`

### Requirement: 重复查看需解锁

The system SHALL require a `share_token` to re-open a daily pouch that has already been opened, valid only until the end of the day.

#### Scenario: reopen without token

- GIVEN a daily pouch already opened by the user
- WHEN the user calls `/pouch/:id/reopen` without a `share_token`
- THEN the server rejects with `code=4031` "请分享后解锁"

#### Scenario: reopen with valid token

- GIVEN the user has shared and obtained a `share_token`
- WHEN the user calls `/pouch/:id/reopen` with the token before 24:00
- THEN the server returns the full content again

