# contact Specification

## Purpose
TBD - created by archiving change add-contact-management. Update Purpose after archive.
## Requirements
### Requirement: 手动录入唯一性

The system SHALL store contacts entered only by the user, and deduplicate by `(user_id, name, birthday)`.

#### Scenario: duplicate on import

- GIVEN a user already has contact `{name:"妈妈", birthday:"1965-03-08"}`
- WHEN the user imports the same record via `/contacts/import`
- THEN the existing record is updated (non-null fields win) rather than duplicated

### Requirement: 禁止自动采集

The system SHALL NOT provide any API or client path that reads the device address book or WeChat friend list.

#### Scenario: no address book access

- GIVEN any client state
- WHEN the user opens the contact creation page
- THEN the form is empty and no system contact picker is invoked

### Requirement: 录入后价值反馈

The system SHALL trigger generation of a pending birthday pouch for the contact's birthday date upon contact creation, and inform the user.

#### Scenario: contact created triggers pouch

- GIVEN a user creates contact `{name:"妈妈", birthday:"1965-03-08"}`
- WHEN the create succeeds
- THEN a `Pouch{kind:"node", source_id:contact.id, status:"pending"}` is created for the next occurrence of March 8
- AND the API response includes a hint message about the unlocked pouch

