package model

import coreModuleType "github.com/Kdot729/go-core-module/types"

type CategoryLookup struct {
	Category   string
	TargetUPCs coreModuleType.StringSlice
}

type CategoriesLookup []CategoryLookup
