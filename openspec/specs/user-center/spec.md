# user-center Specification

## Purpose
TBD - created by archiving change add-user-center. Update Purpose after archive.
## Requirements
### Requirement: 数据导出

The system SHALL allow a user to request a full export of their personal data and provide a downloadable link valid for 7 days.

#### Scenario: export job

- GIVEN a user requests `/user/export`
- WHEN the job completes
- THEN an `export_jobs` row with `oss_url` and `expires_at = now+7d` exists
- AND the export JSON contains profile, contacts, nodes, and pouches

### Requirement: 注销与撤销

The system SHALL soft-delete an account on cancellation request and physically delete all related data after 7 calendar days, unless the user revokes within that window.

#### Scenario: revoke within 7 days

- GIVEN a user requested cancellation 3 days ago
- WHEN the user calls `/user/cancel-account/revoke`
- THEN `users.status` is restored to 1
- AND no data is deleted

#### Scenario: physical deletion after 7 days

- GIVEN a user requested cancellation 8 days ago and did not revoke
- WHEN the daily deletion cron runs
- THEN the user's contacts, nodes, pouches, and share_logs are deleted
- AND the user row is deleted (or fully anonymized)

### Requirement: 历史收藏

The system SHALL allow a user to favorite, unfavorite, and delete a pouch from their history without affecting quota or other users.

#### Scenario: favorite then delete

- GIVEN a user has an opened pouch in history
- WHEN the user favorites it then deletes it
- THEN the pouch is marked deleted (soft) and no longer appears in history
- AND no other user's data is affected

