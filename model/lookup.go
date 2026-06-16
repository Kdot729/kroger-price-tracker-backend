package model

import coreModuleType "go-core-module/types"

type CategoryLookup struct {
	Category   string
	TargetUPCs coreModuleType.StringSlice
}

type CategoriesLookup []CategoryLookup
