package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"yuntools/internal/cloud"
	"yuntools/internal/theme"
)

func (a *App) editAccount(p cloud.Account) {
	p.Provider = cloud.NormalizeProvider(p.Provider)
	if p.Region == "" {
		p.Region = defaultRegionForProvider(p.Provider)
	}
	title := "添加云账号"
	if p.ID != "" {
		title = "编辑云账号"
	}
	a.dialog = &form{Kind: "account", Title: title, Account: p, Fields: map[string]string{"provider": p.Provider, "name": p.Name, "region": p.Region, "ak": p.AccessKeyID, "secret": p.AccessKeySecret, "token": p.SecurityToken}}
}
func (a *App) openExportAccounts() {
	if len(a.profiles) == 0 {
		a.err = "没有可导出的云账号"
		return
	}
	a.err = ""
	a.dialog = &form{Kind: "export-accounts", Title: "加密导出云账号", Fields: map[string]string{"password": "", "confirm": ""}}
}
func (a *App) openImportAccounts() {
	if a.p.PickFiles == nil {
		a.err = "当前平台不支持文件选择"
		return
	}
	a.async(func(ctx context.Context) (func(), error) {
		paths, err := a.p.PickFiles()
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		path := paths[0]
		return func() {
			a.err = ""
			a.dialog = &form{Kind: "import-accounts", Title: "导入加密账号备份", Fields: map[string]string{"path": path, "password": ""}}
		}, nil
	})
}
func (a *App) validateAccount(p cloud.Account) {
	a.async(func(ctx context.Context) (func(), error) {
		c, e := a.p.Storage(p)
		if e != nil {
			return nil, e
		}
		b, e := c.ListBuckets(ctx)
		scheme := strings.ToUpper(cloud.ProviderStorageScheme(p.Provider))
		return func() {
			a.notice = fmt.Sprintf("%s：%s 已连通，%d 个空间。", p.Name, scheme, len(b))
		}, e
	})
}
func (a *App) removeAccount(p cloud.Account) {
	if a.jobs != nil && a.jobs.HasActive(p.ID) {
		a.err = "该账号还有未完成任务，请先完成或移除这些任务"
		return
	}
	a.confirm = &confirmation{Title: "确认移除账号", Detail: "从这台电脑删除 " + p.Name + " 的密钥。\n云上的资源不会删。", Run: func() {
		a.async(func(ctx context.Context) (func(), error) {
			e := a.accounts.Delete(p.ID)
			if e != nil {
				return nil, e
			}
			profiles, e := a.accounts.List()
			return func() {
				a.profiles = profiles
				if a.accountID == p.ID {
					a.switchAccount("")
					if len(profiles) > 0 {
						a.switchAccount(profiles[0].ID)
					}
				}
				a.notice = "账号已删除"
			}, e
		})
	}}
}

type fieldSpec struct {
	key, label, placeholder     string
	secret, readOnly, multiline bool
}

func (a *App) dialogView(c *ui.Context) {
	if a.dialog == nil {
		return
	}
	f := a.dialog
	p := theme.Colors(a.dark)
	_, viewportHeight := c.Size()
	formHeight := min(float32(620), max(float32(300), viewportHeight-96))
	open := true
	panel := ui.Modal(c.Key("form:"+f.Kind), &open, func() {
		ui.Column(c).Width(520).MaxHeight(formHeight).Gap(18).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, f.Title).FontSize(19).FontWeight(650).Grow(1)
				iconButton(c, "关闭对话框", "close-line", a.busy > 0, func() { a.dialog = nil })
			})
			if f.Kind != "account" {
				ui.Text(c, "账号："+f.Account.Name).FontSize(11).TextColor(p.Muted)
			} else {
				ui.Text(c, accountFormHint(f.Fields["provider"])).FillWidth().FontSize(12).TextColor(p.Muted)
			}
			if (f.Kind == "whitelist" || f.Kind == "export-accounts" || f.Kind == "import-accounts") && a.err != "" {
				ui.Text(c, a.err).FillWidth().MaxLines(3).FontSize(12).TextColor(p.Red).Selectable().Tooltip(a.err)
			}
			var specs []fieldSpec
			switch f.Kind {
			case "account":
				prov := cloud.NormalizeProvider(f.Fields["provider"])
				akLabel, akPlaceholder := "AccessKey ID", "RAM 用户 AccessKey ID"
				skLabel := "AccessKey Secret"
				if prov == cloud.ProviderTencent {
					akLabel, akPlaceholder = "SecretId", "腾讯云 API SecretId"
					skLabel = "SecretKey"
				} else if prov == cloud.ProviderQiniu {
					akLabel, akPlaceholder = "AccessKey (AK)", "七牛云控制台密钥管理中的 AK"
					skLabel = "SecretKey (SK)"
				}
				specs = []fieldSpec{
					{key: "provider", label: "云厂商", readOnly: f.Account.ID != ""},
					{key: "name", label: "账号名称", placeholder: "例如：生产环境 / 个人账号"},
					{key: "region", label: "默认地域", placeholder: defaultRegionForProvider(prov)},
					{key: "ak", label: akLabel, placeholder: akPlaceholder, secret: true},
					{key: "secret", label: skLabel, placeholder: "仅加密保存到本机", secret: true},
				}
				if prov != cloud.ProviderQiniu {
					specs = append(specs, fieldSpec{key: "token", label: "STS Token（可选）", placeholder: "临时凭据的 SecurityToken", secret: true})
				}
			case "bucket":
				specs = []fieldSpec{{key: "name", label: "Bucket 名称", placeholder: "全局唯一的小写名称"}, {key: "region", label: "地域", placeholder: "cn-hangzhou"}}
			case "directory":
				specs = []fieldSpec{{key: "key", label: "文件夹路径", placeholder: "documents/"}}
			case "domain":
				specs = []fieldSpec{{key: "domain", label: "解析域名", placeholder: "example.com"}}
			case "record":
				specs = []fieldSpec{{key: "rr", label: "主机记录", placeholder: "@ / www / api"}, {key: "type", label: "记录类型", placeholder: "A"}, {key: "value", label: "记录值", placeholder: "IP 地址或目标域名"}, {key: "ttl", label: "TTL（秒）", placeholder: "600"}, {key: "priority", label: "MX 优先级", placeholder: "10"}}
			case "copy", "move":
				specs = []fieldSpec{{key: "source", label: "源对象", readOnly: true}, {key: "destination", label: "目标对象路径", placeholder: "folder/file.txt"}}
			case "metadata":
				specs = []fieldSpec{{key: "source", label: "对象路径", readOnly: true}, {key: "size", label: "对象大小", readOnly: true}, {key: "etag", label: "ETag", readOnly: true}, {key: "metadata", label: "自定义元数据（JSON）", placeholder: "{}", multiline: true}}
			case "object-link":
				specs = objectLinkFieldSpecs()
			case "whitelist":
				specs = []fieldSpec{{key: "name", label: "目标名称"}, {key: "sourceIP", label: "指定 IP（可选）", placeholder: "例如 203.0.113.10，留空使用页面当前 IP"}, {key: "kind", label: "资源类型", readOnly: true}, {key: "id", label: "资源 ID", readOnly: true}, {key: "region", label: "地域", readOnly: true}}
				if cloud.IsFirewallRuleKind(f.Fields["kind"]) {
					specs = append(specs, fieldSpec{key: "protocol", label: "协议（tcp / udp）"}, fieldSpec{key: "ports", label: "目的端口范围", placeholder: "22/22 或 443/443"})
				} else if cloud.NormalizeProvider(f.Account.Provider) != cloud.ProviderTencent {
					specs = append(specs, fieldSpec{key: "group", label: "白名单分组", placeholder: "yuntools"})
				}
			case "certificate":
				specs = []fieldSpec{{key: "domains", label: "证书域名", placeholder: "example.com, *.example.com", multiline: true}, {key: "email", label: "ACME 联系邮箱", placeholder: "admin@example.com"}}
			case "export-accounts":
				specs = []fieldSpec{{key: "password", label: "迁移密码（至少 6 位）", placeholder: "用于加密导出文件，导入时需输入此密码", secret: true}, {key: "confirm", label: "确认密码", placeholder: "再次输入迁移密码", secret: true}}
			case "import-accounts":
				specs = []fieldSpec{{key: "path", label: "备份文件", readOnly: true}, {key: "password", label: "解密密码", placeholder: "输入导出时设置的迁移密码", secret: true}}
			}
			ui.Scroll(c).MaxHeight(min(float32(440), formHeight-180)).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(14).PaddingEnd(12).Children(func() {
					for i, spec := range specs {
						spec := spec
						ui.Column(c.Key(spec.key)).FillWidth().Gap(6).Children(func() {
							ui.Text(c, spec.label).FontSize(12).TextColor(p.Muted)
							value := f.Fields[spec.key]
							var input ui.Element
							if spec.key == "provider" {
								if spec.readOnly {
									display := cloud.ProviderDisplayName(value)
									input = ui.TextInput(c, &display)
								} else {
									providerOptions := []string{"阿里云", "腾讯云", "七牛云"}
									providerCodes := map[string]string{
										"阿里云": cloud.ProviderAliyun,
										"腾讯云": cloud.ProviderTencent,
										"七牛云": cloud.ProviderQiniu,
									}
									selected := cloud.ProviderDisplayName(value)
									input = ui.Select(c, &selected, providerOptions)
									if input.Changed() {
										if code, ok := providerCodes[selected]; ok {
											prev := cloud.NormalizeProvider(f.Fields["provider"])
											value = code
											f.Fields["provider"] = code
											f.Account.Provider = code
											if f.Fields["region"] == "" || f.Fields["region"] == defaultRegionForProvider(prev) {
												f.Fields["region"] = defaultRegionForProvider(code)
											}
										}
									}
								}
							} else if spec.key == "type" {
								input = ui.Select(c, &value, []string{"A", "AAAA", "CNAME", "TXT", "MX", "CAA", "NS", "SRV"})
							} else if spec.key == "region" && !spec.readOnly {
								prov := f.Account.Provider
								if f.Kind == "account" {
									prov = f.Fields["provider"]
								}
								input = regionSelectForProvider(c, prov, &value)
							} else if spec.multiline {
								input = ui.TextArea(c, &value).Height(90)
							} else {
								input = ui.TextInput(c, &value)
							}
							input.FillWidth().Label(spec.label).Placeholder(spec.placeholder).ReadOnly(spec.readOnly).Disabled(a.busy > 0)
							if spec.secret {
								input.Password()
							}
							if i == 0 {
								input.AutoFocus()
							}
							if input.Changed() {
								f.Fields[spec.key] = value
							}
							if f.Kind == "whitelist" && spec.key == "sourceIP" {
								automatic := f.Fields["automatic"] == "true"
								if ui.Checkbox(c, &automatic, "自动跟随公网 IP").Changed() {
									if automatic {
										f.Fields["automatic"] = "true"
									} else {
										f.Fields["automatic"] = "false"
									}
								}
								ui.Text(c, whitelistIPHelp(f.Account.Provider, f.Fields["kind"])).FillWidth().FontSize(11).TextColor(p.Muted)
							}
						})
					}
					if f.Kind == "object-link" {
						a.objectLinkFormHelp(c, f)
					}
					if f.Kind == "certificate" {
						ui.Checkbox(c, &f.Staging, "使用测试环境（证书不受浏览器信任）")
						ui.Checkbox(c, &f.Terms, "我已阅读并同意 Let’s Encrypt 服务条款")
						ui.Text(c, "https://letsencrypt.org/repository/").FontSize(10).TextColor(p.Muted)
					}

					if f.Kind == "whitelist" && f.OriginalTarget != nil {
						ui.Text(c, "只改本机这条配置。").FontSize(11).TextColor(p.Muted)
					}
					if f.Kind == "whitelist" && cloud.NormalizeProvider(f.Account.Provider) == cloud.ProviderTencent && !cloud.IsFirewallRuleKind(f.Fields["kind"]) {
						ui.Text(c, "用实例上已绑定的安全组。").FontSize(11).TextColor(p.Muted)
					}
				})
			})
			ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Radius(999).Disabled(a.busy > 0).Clicked() {
					a.dialog = nil
				}
				label := "保存"
				if f.Kind == "object-link" {
					label = "复制访问链接"
				}
				if f.Kind == "certificate" {
					label = "开始签发"
				}
				if f.Kind == "copy" || f.Kind == "move" {
					label = "继续"
				}
				if f.Kind == "export-accounts" {
					label = "选择位置并导出"
				}
				if f.Kind == "import-accounts" {
					label = "解密并导入"
				}
				if primary(c, label, a.busy > 0) {
					a.saveForm()
				}
			})
		})
	})
	panel.Radius(16).Background(p.Card).Border(1, p.Line).Padding(24)
	if !open && a.busy == 0 {
		a.dialog = nil
	}
}
func (a *App) confirmView(c *ui.Context) {
	if a.confirm == nil {
		return
	}
	p := theme.Colors(a.dark)
	confirm := a.confirm
	open := true
	panel := ui.Modal(c.Key("confirmation"), &open, func() {
		ui.Column(c).Width(490).MaxHeight(570).Gap(18).Children(func() {
			ui.Text(c, confirm.Title).FontSize(19).FontWeight(650)
			ui.Scroll(c).FillWidth().MaxHeight(390).Children(func() { ui.Text(c, confirm.Detail).FontSize(12).TextColor(p.Muted) })
			ui.Row(c).FillWidth().Gap(10).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消操作").Radius(999).Clicked() {
					a.confirm = nil
				}
				label := "确认执行"
				if strings.Contains(confirm.Title, "删除") || strings.Contains(confirm.Title, "移除") {
					label = "确认删除"
				}
				if primary(c, label, false) {
					a.confirm = nil
					confirm.Run()
				}
			})
		})
	})
	panel.Radius(16).Background(p.Card).Border(1, p.Line).Padding(24)
	if !open {
		a.confirm = nil
	}
}

func accountFormHint(provider string) string {
	switch cloud.NormalizeProvider(provider) {
	case cloud.ProviderTencent:
		return "SecretId 和 SecretKey 成对填写。"
	case cloud.ProviderQiniu:
		return "AK、SK 在控制台的密钥管理。"
	default:
		return "填 RAM 用户的 AccessKey。"
	}
}

func whitelistIPHelp(_, _ string) string {
	return "留空就用上面的当前 IP。"
}
