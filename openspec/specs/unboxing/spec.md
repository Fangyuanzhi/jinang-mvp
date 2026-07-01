# unboxing Specification

## Purpose
TBD - created by archiving change add-unboxing-interaction. Update Purpose after archive.
## Requirements
### Requirement: 动画时长与跳过

The system SHALL complete the unboxing animation within 1.5–2 seconds and provide a skip control that immediately reveals the full content.

#### Scenario: skip animation

- GIVEN a user opens a pouch
- WHEN the user taps "跳过动画" during the animation
- THEN the full content is revealed immediately
- AND the `/pouch/:id/open` call is fired

### Requirement: 帧率保证

The system SHALL maintain a frame rate of at least 30fps during the animation on mid-range devices, with degraded visuals on low-end devices.

#### Scenario: low-end device degradation

- GIVEN a device with `benchmarkLevel < 5`
- WHEN the user opens a pouch
- THEN particle effects are disabled
- AND the animation still completes within 2s without dropping below 30fps

### Requirement: 内容标准化

The system SHALL render every pouch using the standard template: title+rarity, core solutions, tips, easter egg, actions.

#### Scenario: render any kind

- GIVEN a pouch of kind `daily`, `node`, or `special`
- WHEN the unboxing completes
- THEN the rendered view contains exactly the five standard sections in order

