# pouch-special Specification

## Purpose
TBD - created by archiving change add-special-pouch. Update Purpose after archive.
## Requirements
### Requirement: 配额管理

The system SHALL deduct one quota unit on successful special pouch generation and reject generation when the quota is zero.

#### Scenario: insufficient quota

- GIVEN a user with `free_quota=0`
- WHEN the user calls `/pouch/special/generate`
- THEN the server rejects with `code=4021` "配额不足"
- AND no pouch is created

#### Scenario: concurrent generation

- GIVEN a user with `free_quota=1`
- WHEN two `/pouch/special/generate` requests arrive concurrently
- THEN exactly one succeeds and the other is rejected with `code=4021`

### Requirement: 生成响应时限

The system SHALL return a generated special pouch within 5 seconds, falling back to a pure-template version if AI polishing times out.

#### Scenario: AI timeout fallback

- GIVEN AI service is unreachable
- WHEN the user requests generation
- THEN the server returns a pure-template pouch within 5s
- AND the pouch content is marked "仅供参考"

### Requirement: 推荐中立

The system SHALL append "仅供参考" to every recommendation and SHALL NOT use absolute terms like "最优", "最便宜", "必买".

#### Scenario: content audit

- GIVEN a generated special pouch
- WHEN the content is inspected
- THEN every recommendation item ends with "（仅供参考）"
- AND no item contains forbidden absolute terms

