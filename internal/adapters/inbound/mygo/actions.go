package mygo

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/testurl"
	"github.com/xuthus5/boxd/kernel"
)

func (c *Controller) startKernel() {
	c.run("启动内核", func(ctx context.Context, app control.Application) error { return app.Kernel().Start(ctx) })
}

func (c *Controller) stopKernel() {
	c.run("停止内核", func(ctx context.Context, app control.Application) error { return app.Kernel().Stop(ctx) })
}

func (c *Controller) restartKernel() {
	c.run("重启内核", func(ctx context.Context, app control.Application) error { return app.Kernel().Restart(ctx) })
}

func (c *Controller) refreshSubscription(id string) {
	c.run("刷新订阅", func(ctx context.Context, app control.Application) error {
		_, err := app.Subscriptions().Refresh(ctx, id)
		return err
	})
}

func (c *Controller) refreshAllSubscriptions() {
	c.run("刷新全部订阅", func(ctx context.Context, app control.Application) error {
		_, err := app.Subscriptions().RefreshAll(ctx)
		return err
	})
}

func (c *Controller) runSchedulerOnce() {
	c.run("同步订阅", func(ctx context.Context, app control.Application) error {
		_, err := app.Scheduler().RunOnce(ctx)
		return err
	})
}

func (c *Controller) refreshRuleSet(name string) {
	c.run("刷新规则集", func(ctx context.Context, app control.Application) error {
		_, err := app.RuleSets().Refresh(ctx, name)
		return err
	})
}

func (c *Controller) refreshAllRuleSets() {
	c.run("刷新全部规则集", func(ctx context.Context, app control.Application) error {
		_, err := app.RuleSets().RefreshAll(ctx)
		return err
	})
}

func (c *Controller) flushDNS() {
	c.run("刷新 DNS 缓存", func(ctx context.Context, app control.Application) error { return app.DNS().Flush(ctx) })
}

func (c *Controller) testDNS() {
	if c.runtime == nil || c.busy {
		return
	}
	c.busy = true
	c.dnsResults = nil
	c.setNotice("DNS 探测中…", false)
	c.window.Invalidate()
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 20*time.Second)
		defer cancel()
		results, err := app.DNS().Test(ctx)
		c.window.Update(func() {
			c.busy = false
			if err != nil {
				c.setNotice("DNS 探测失败："+err.Error(), true)
			} else {
				c.dnsResults = results
				c.setNotice("DNS 探测完成", false)
			}
			c.invalidate()
			c.refresh(false)
		})
	}()
}

func (c *Controller) testNodes(ids []string, kind control.NodeTestKind, target string) {
	if c.runtime == nil || c.busy || len(ids) == 0 {
		return
	}
	if kind == control.NodeTestKindURL {
		target = strings.TrimSpace(target)
		if c.nodeTestURLCustom && target == "" {
			c.setNotice("请填写自定义测速 URL", true)
			c.invalidate()
			return
		}
		if target != "" && !testurl.Valid(target) {
			c.setNotice("测速 URL 必须是有效的 http:// 或 https:// 地址", true)
			c.invalidate()
			return
		}
	}
	c.busy = true
	c.nodeTesting = true
	c.setNotice("节点测速中…", false)
	for _, id := range ids {
		c.nodeTests[id] = "测速中…"
	}
	c.invalidate()
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 90*time.Second)
		defer cancel()
		const batchSize = 200
		outcomes := make([]control.NodeTestOutcome, 0, len(ids))
		var firstErr error
		for start := 0; start < len(ids); start += batchSize {
			end := min(start+batchSize, len(ids))
			batch, err := app.Nodes().Test(ctx, control.NodeTestRequest{NodeIDs: ids[start:end], Kind: kind, URL: target})
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			outcomes = append(outcomes, batch...)
		}
		c.runOnUI(func() {
			c.busy = false
			c.nodeTesting = false
			for _, outcome := range outcomes {
				if outcome.Error != "" {
					c.nodeTests[outcome.NodeID] = "失败 · " + oneLine(outcome.Error)
				} else {
					c.nodeTests[outcome.NodeID] = duration(outcome.Latency)
				}
			}
			if firstErr != nil {
				c.setNotice("部分节点测速失败："+firstErr.Error(), true)
			} else {
				c.setNotice(fmt.Sprintf("已完成 %d 个节点测速", len(outcomes)), false)
			}
			c.invalidate()
			c.refresh(false)
		})
	}()
}

func (c *Controller) testAllNodes(kind control.NodeTestKind, target string) {
	ids := make([]string, 0, len(c.snapshot.Catalog.Nodes))
	for _, node := range c.snapshot.Catalog.Nodes {
		ids = append(ids, node.ID)
	}
	c.testNodes(ids, kind, target)
}

func (c *Controller) selectGroupMember(groupID, nodeID string) {
	if nodeID == "" {
		return
	}
	c.run("切换策略组节点", func(ctx context.Context, app control.Application) error {
		return app.Egress().SelectGroupMember(ctx, groupID, nodeID)
	})
}

func (c *Controller) setRouteMode(mode control.RouteMode) {
	if mode == c.snapshot.Routes.Mode {
		return
	}
	c.run("切换路由模式", func(ctx context.Context, app control.Application) error {
		_, err := app.Routes().SetMode(ctx, mode)
		return err
	})
}

func (c *Controller) setDefaultEgress(ref control.EgressRef) {
	c.run("设置默认出口", func(ctx context.Context, app control.Application) error {
		_, err := app.Routes().SetDefaultEgress(ctx, ref)
		return err
	})
}

func (c *Controller) patchRouteLayer(id string, patch control.RouteLayerPatch) {
	c.run("更新策略层", func(ctx context.Context, app control.Application) error {
		_, err := app.Routes().PatchLayer(ctx, id, patch)
		return err
	})
}

func (c *Controller) moveRule(id string, delta int) {
	if c.runtime == nil || c.busy {
		return
	}
	rules := append([]control.RouteRule(nil), c.snapshot.Routes.Rules...)
	index := -1
	for i := range rules {
		if rules[i].ID == id {
			index = i
			break
		}
	}
	to := index + delta
	if index < 0 || to < 0 || to >= len(rules) {
		return
	}
	rules[index], rules[to] = rules[to], rules[index]
	c.run("调整规则顺序", func(ctx context.Context, app control.Application) error {
		_, err := app.Routes().ReplaceRules(ctx, rules)
		return err
	})
}

func (c *Controller) patchDNSRule(id string, patch control.DNSRulePatch) {
	c.run("更新 DNS 规则", func(ctx context.Context, app control.Application) error {
		_, err := app.DNS().PatchRule(ctx, id, patch)
		return err
	})
}

func (c *Controller) moveDNSRule(id string, delta int) {
	if c.runtime == nil || c.busy {
		return
	}
	rules := append([]control.DNSRule(nil), c.snapshot.DNS.Rules...)
	index := -1
	for i := range rules {
		if rules[i].ID == id {
			index = i
			break
		}
	}
	to := index + delta
	if index < 0 || to < 0 || to >= len(rules) {
		return
	}
	rules[index], rules[to] = rules[to], rules[index]
	c.run("调整 DNS 规则顺序", func(ctx context.Context, app control.Application) error {
		_, err := app.DNS().ReplaceRules(ctx, rules)
		return err
	})
}

func (c *Controller) saveSettings() {
	maxAttempts, err := strconv.Atoi(strings.TrimSpace(c.settingsDraft[control.SettingSubscriptionMaxAttempts]))
	if err != nil || maxAttempts < 1 || maxAttempts > 10 {
		c.setNotice("同步重试次数必须是 1 到 10 之间的整数", true)
		c.window.Invalidate()
		return
	}
	values := map[string]string{
		control.SettingAutoRefresh:                strconv.FormatBool(settingBool(c.settingsDraft, control.SettingAutoRefresh, true)),
		control.SettingSubscriptionMaxAttempts:    strconv.Itoa(maxAttempts),
		control.SettingSubscriptionConflictPolicy: strings.TrimSpace(c.settingsDraft[control.SettingSubscriptionConflictPolicy]),
	}
	if values[control.SettingSubscriptionConflictPolicy] == "" {
		values[control.SettingSubscriptionConflictPolicy] = control.SubscriptionConflictFollowRemote
	}
	c.run("保存设置", func(ctx context.Context, app control.Application) error {
		for key, value := range values {
			if _, err := app.Settings().Set(ctx, key, value); err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *Controller) saveRuntimeLogLevel() {
	if c.runtime == nil || c.busy {
		return
	}
	level := control.NormalizeRuntimeLogLevel(c.settingsDraft[control.SettingRuntimeLogLevel])
	c.settingsDraft[control.SettingRuntimeLogLevel] = level
	c.run("保存日志采集级别", func(ctx context.Context, app control.Application) error {
		_, err := app.Settings().Set(ctx, control.SettingRuntimeLogLevel, level)
		return err
	})
}

func (c *Controller) openDataDirectory() {
	if c.runtime == nil || strings.TrimSpace(c.runtime.DataDir) == "" {
		c.setNotice("数据目录不可用", true)
		return
	}
	if c.options.OnOpenPath == nil {
		c.setNotice("当前环境不支持打开文件管理器", true)
		return
	}
	if err := c.options.OnOpenPath(c.runtime.DataDir); err != nil {
		c.setNotice("打开数据目录失败："+err.Error(), true)
	}
}

func (c *Controller) setKernelAutoStart(enabled bool) {
	if c.runtime == nil || c.busy {
		return
	}
	key := control.SettingKernelAutoStart
	previous, existed := c.settingsDraft[key]
	c.settingsDraft[key] = strconv.FormatBool(enabled)
	c.busy = true
	c.setNotice("正在保存内核自启动设置…", false)
	c.window.Invalidate()
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 20*time.Second)
		defer cancel()
		_, err := app.Settings().Set(ctx, key, strconv.FormatBool(enabled))
		c.window.Update(func() {
			c.busy = false
			if err != nil {
				if existed {
					c.settingsDraft[key] = previous
				} else {
					delete(c.settingsDraft, key)
				}
				c.setNotice("内核自启动设置失败："+err.Error(), true)
			} else {
				c.setNotice("内核自启动设置已保存", false)
			}
			c.invalidate()
			c.refresh(false)
		})
	}()
}

func (c *Controller) setDNSStrategy(strategy string) {
	if strategy == "" || strategy == c.snapshot.DNS.Strategy {
		return
	}
	c.run("更新 DNS 策略", func(ctx context.Context, app control.Application) error {
		_, err := app.DNS().Patch(ctx, control.DNSProfilePatch{Strategy: &strategy})
		return err
	})
}

func (c *Controller) setDNSCache(enabled bool) {
	if enabled == c.snapshot.DNS.Cache {
		return
	}
	c.run("更新 DNS 缓存", func(ctx context.Context, app control.Application) error {
		_, err := app.DNS().Patch(ctx, control.DNSProfilePatch{Cache: &enabled})
		return err
	})
}

func (c *Controller) closeConnection(id int64) {
	c.run("关闭连接", func(ctx context.Context, app control.Application) error {
		return app.Observability().CloseConnection(ctx, id)
	})
}

func (c *Controller) closeAllConnections() {
	c.run("关闭全部连接", func(ctx context.Context, app control.Application) error {
		count, err := app.Observability().CloseConnections(ctx, kernel.ConnectionFilter{})
		if err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("当前没有可关闭的连接")
		}
		return nil
	})
}

func (c *Controller) copyLog(line mergedLog) {
	text := formatLogForCopy(line)
	mygo.Clipboard.WriteText(text)
	c.setNotice("日志已复制到剪贴板", false)
	c.invalidate()
}

func (c *Controller) copyTerminalCommand(label, command string) {
	mygo.Clipboard.WriteText(command)
	c.setNotice(label+" 命令已复制到剪贴板", false)
	c.invalidate()
}

func (c *Controller) refreshTerminalAccess() {
	if c.runtime == nil || c.busy {
		return
	}
	c.busy = true
	c.setNotice("正在重新检测终端地址…", false)
	c.invalidate()
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 20*time.Second)
		defer cancel()
		access, err := app.Terminal().Access(ctx, true)
		c.window.Update(func() {
			c.busy = false
			if err != nil {
				c.setNotice("重新检测终端地址失败："+err.Error(), true)
			} else {
				c.snapshot.Terminal = access
				c.setNotice("终端地址已重新检测", false)
			}
			c.invalidate()
		})
	}()
}

func formatLogForCopy(line mergedLog) string {
	return line.Time.Local().Format("2006-01-02 15:04:05.000") + " [" + strings.ToUpper(line.Level) + "] " + line.Message
}

func (c *Controller) setLogFilter(value int) {
	if value < 0 || value > 2 {
		return
	}
	c.logFilter = value
	c.invalidate()
}

func (c *Controller) submitEditor() {
	if c.runtime == nil || c.runtime.Control == nil || c.busy {
		return
	}
	editor := c.editor
	if issues := editor.issues(c.snapshot); len(issues) > 0 {
		c.editorErr = ""
		c.invalidate()
		return
	}
	c.busy = true
	c.editorErr = ""
	c.setNotice("保存中…", false)
	c.invalidate()
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 45*time.Second)
		defer cancel()
		err := c.saveEditor(ctx, app, editor)
		c.window.Update(func() {
			c.busy = false
			if err != nil {
				c.editorOpen = true
				c.editorOpenSig.Set(true)
				c.editorErr = err.Error()
				c.setNotice("保存失败："+err.Error(), true)
				c.invalidate()
				return
			}
			c.editorOpen = false
			c.editorOpenSig.Set(false)
			c.editorErr = ""
			c.setNotice("保存完成", false)
			c.invalidate()
			c.refresh(false)
		})
	}()
}
