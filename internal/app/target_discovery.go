package app

import (
	"strings"

	"yuntools/internal/cloud"
)

type discoveryState struct {
	request uint64
	scope   string
	loading bool
	failed  bool
	message string
}

func resourceKindName(kind string) string {
	return resourceKindNameForProvider(cloud.ProviderAliyun, kind)
}

func resourceKindNameForProvider(provider, kind string) string {
	if cloud.NormalizeProvider(provider) == cloud.ProviderTencent {
		switch kind {
		case "rds":
			return "云数据库 MySQL"
		case "redis":
			return "缓存 Redis"
		case "ecs":
			return "VPC 安全组"
		case "lighthouse":
			return "轻量应用服务器"
		default:
			return kind
		}
	}
	switch kind {
	case "rds":
		return "云数据库 RDS"
	case "redis":
		return "缓存 Redis"
	case "ecs":
		return "服务器安全组"
	case "lighthouse":
		return "轻量应用服务器"
	default:
		return kind
	}
}

func (a *App) targetDiscoveryScope() string {
	return a.accountID + "\x00" + a.resourceKind + "\x00" + strings.TrimSpace(a.region)
}
func (a *App) resetTargetDiscovery() {
	a.targetDiscovery.request++
	a.targetDiscovery.scope = a.targetDiscoveryScope()
	a.targetDiscovery.loading = false
	a.targetDiscovery.failed = false
	a.targetDiscovery.message = ""
	a.targets = nil
}
func (a *App) targetDiscoveryText() string {
	if a.targetDiscovery.message != "" && a.targetDiscovery.scope == a.targetDiscoveryScope() {
		return a.targetDiscovery.message
	}
	if a.accountID == "" {
		return "先选账号。"
	}
	provider := a.currentProvider()
	return resourceRegionNameForProvider(provider, strings.TrimSpace(a.region)) + " · " + resourceKindNameForProvider(provider, a.resourceKind)
}
