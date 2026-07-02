# compliance-tracking Specification

## Purpose
TBD - created by archiving change add-compliance-tracking. Update Purpose after archive.
## Requirements
### Requirement: 首次启动隐私前置

The system SHALL display a privacy policy dialog on first launch and block all network calls until the user agrees.

#### Scenario: decline privacy

- GIVEN a fresh install with no `privacy_agreed_at`
- WHEN the user taps "不同意"
- THEN the app shows a toast and exits
- AND no network call has been made

#### Scenario: agree privacy

- GIVEN a fresh install
- WHEN the user taps "同意"
- THEN `privacy_agreed_at` is set (locally and remotely after login)
- AND normal app flow proceeds

### Requirement: 内容审核

The system SHALL reject any pouch content containing forbidden terms ("买入","抄底","必涨","最优","最便宜","必买","代买","抢票") or sensitive words before persistence.

#### Scenario: forbidden term rejection

- GIVEN a generated pouch content contains "必买"
- WHEN the content audit runs
- THEN the content is rejected
- AND an alert event is recorded

### Requirement: 关键埋点

The system SHALL record page-view, pouch-click, pouch-open, favorite, share, contact-add, bind-phone, subscribe, special-generate, ad-watch, and invite-success events with user id, timestamp, and properties.

#### Scenario: pouch open event

- GIVEN a user opens a daily pouch
- WHEN the open animation completes and `/pouch/:id/open` succeeds
- THEN an event `pouch_open` is enqueued with `{pouch_id, kind, rarity}`
- AND the event is eventually persisted on the server

### Requirement: 接口限流

The system SHALL rate-limit `/pouch/special/generate` to 10 requests per minute per user and `/share/callback` to 30 per minute per user.

#### Scenario: exceed generate limit

- GIVEN a user has called `/pouch/special/generate` 10 times in the last 60s
- WHEN the user calls it again
- THEN the server responds with HTTP 429 and `code=4290`

