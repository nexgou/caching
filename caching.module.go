package caching

import (
	"github.com/nexgou/server/src/common"
	"github.com/nexgou/server/src/core"
	"github.com/nexgou/server/src/logger"
)

// Module is a ready-to-use Nexgou module that registers and exports CacheService.
// The default backend is an in-memory store with TTL and background eviction.
//
// Usage:
//
//	var AppModule = nexgou.Module(nexgou.ModuleOptions{
//	    Imports: []nexgou.IModule{nexgou.LogModule, caching.Module},
//	})
//
//	func NewProductService(cache *caching.CacheService) *ProductService { ... }
var Module common.IModule = core.NewModule(common.ModuleOptions{
	Imports: []common.IModule{
		logger.LogModule,
	},
	Providers: []any{NewCacheService},
	Exports:   []any{NewCacheService},
})
