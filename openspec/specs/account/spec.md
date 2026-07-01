# account Specification

## Purpose
TBD - created by archiving change add-account-system. Update Purpose after archive.
## Requirements
### Requirement: 微信小程序登录

The system SHALL authenticate a WeChat mini-program user by exchanging `code` for OpenID via `jscode2session`, find-or-create a `User` with `wx_open_id`, and issue a JWT.

#### Scenario: first mini-program login

- GIVEN no existing user with OpenID `oABC`
- WHEN the client POSTs `/auth/wx/mp/login` with a valid `code`
- THEN the server creates a `User{wx_open_id:"oABC"}`
- AND returns a JWT and the user profile

#### Scenario: returning mini-program login

- GIVEN a user with OpenID `oABC` exists
- WHEN the client POSTs `/auth/wx/mp/login` with a valid `code`
- THEN the server reuses the existing user
- AND returns a JWT and the user profile

### Requirement: 短信验证码限流

The system SHALL limit SMS verification codes to at most 1 per 60s per phone number and 10 per 24h per IP.

#### Scenario: too frequent per phone

- GIVEN a code was sent to `13800000000` less than 60s ago
- WHEN the client requests another code for the same number
- THEN the server rejects with `code=4291` and msg "请稍后再试"

#### Scenario: exceeded IP quota

- GIVEN IP `1.2.3.4` has triggered 10 sends in 24h
- WHEN the client requests another code from the same IP
- THEN the server rejects with `code=4292`

### Requirement: 双端账号绑定

The system SHALL allow a WeChat-only user to bind a phone number, and an H5 phone-only user to bind a WeChat identity, merging into a single `User` record.

#### Scenario: bind phone on mini-program

- GIVEN a user logged in via WeChat only
- WHEN the user submits a valid phone + verification code via `/auth/bind/phone`
- THEN the user's `phone` field is set
- AND any pre-existing user with the same phone has its WeChat identity merged (latest wins, conflicts flagged for review)

### Requirement: 隐私前置

The system SHALL NOT request any sensitive permission or send any SMS before the user explicitly agrees to the privacy policy on first launch.

#### Scenario: first launch denial

- GIVEN a fresh install with no privacy-agreement record
- WHEN the user declines the privacy policy
- THEN the app exits to the home screen and makes no network calls

