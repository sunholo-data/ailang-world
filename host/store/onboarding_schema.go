package store

import _ "embed"

const onboardingVersion = 14

//go:embed onboarding_schema.sql
var onboardingSchemaSQL string
