// Package reserved pins foundational dependencies that are not yet imported
// by business code. It exists so `go mod tidy` keeps them in go.mod for the
// downstream changes (account-system uses jwt; daily-pouch uses cron).
package reserved

import (
	_ "github.com/golang-jwt/jwt/v5"
	_ "github.com/robfig/cron/v3"
)
