package controlplane

import "github.com/xuthus5/boxd/control"

var auditActionLabels = map[string]string{
	"kernel.start":                    "启动内核",
	"kernel.stop":                     "停止内核",
	"kernel.restart":                  "重启内核",
	"subscriptions.save":              "保存订阅",
	"subscriptions.patch":             "更新订阅",
	"subscriptions.delete":            "删除订阅",
	"subscriptions.refresh":           "同步订阅",
	"nodes.save":                      "保存节点",
	"nodes.delete":                    "删除节点",
	"nodes.import":                    "导入节点",
	"nodes.import_links":              "导入分享链接",
	"nodes.test":                      "节点测速",
	"nodes.delay":                     "节点延迟测试",
	"egress.save_node":                "保存出口节点",
	"egress.save_group":               "保存策略组",
	"egress.save_chain":               "保存代理链路",
	"egress.delete_node":              "删除出口节点",
	"egress.delete_group":             "删除策略组",
	"egress.delete_chain":             "删除代理链路",
	"egress.select_group_member":      "切换策略组节点",
	"inbounds.save":                   "保存入站",
	"inbounds.delete":                 "删除入站",
	"routes.set_mode":                 "切换路由模式",
	"routes.set_default_egress":       "设置默认出口",
	"routes.set_presets":              "更新路由预设",
	"routes.save_rule":                "保存路由规则",
	"routes.delete_rule":              "删除路由规则",
	"routes.replace_rules":            "调整路由规则顺序",
	"dns.update":                      "更新 DNS 配置",
	"dns.patch":                       "更新 DNS 配置",
	"dns.save_rule":                   "保存 DNS 规则",
	"dns.patch_rule":                  "更新 DNS 规则",
	"dns.delete_rule":                 "删除 DNS 规则",
	"dns.replace_rules":               "调整 DNS 规则顺序",
	"dns.flush":                       "刷新 DNS 缓存",
	"dns.test":                        "DNS 探测",
	"rulesets.refresh":                "刷新规则集",
	"settings.set":                    "保存设置",
	"profile.ensure_defaults":         "初始化默认配置",
	"profile.reconcile":               "重新应用配置",
	"profile.apply":                   "应用配置",
	"observability.close_connection":  "关闭连接",
	"observability.close_connections": "关闭全部连接",
}

func auditActionLabel(action string) string {
	if label := auditActionLabels[action]; label != "" {
		return label
	}
	return action
}

func auditActivityMessage(event control.AuditEvent) string {
	label := auditActionLabel(event.Action)
	for _, key := range []string{"name", "node_id", "group_id", "chain_id", "subscription_id"} {
		if value, ok := event.Detail[key].(string); ok && value != "" {
			return label + "：" + value
		}
	}
	return label
}

func auditActivityFields(event control.AuditEvent) map[string]any {
	fields := make(map[string]any, 4+len(event.Detail))
	fields["action"] = event.Action
	if event.Actor != "" {
		fields["actor"] = event.Actor
	}
	if event.Source != "" {
		fields["source"] = event.Source
	}
	for key, value := range event.Detail {
		fields[key] = value
	}
	return fields
}
