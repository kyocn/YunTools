package app

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// friendlyError receives only redacted text. Keep service details available for
// support, especially the exact RAM action, without guessing whether a write ran.
func friendlyError(detail string) string {
	lower := strings.ToLower(detail)
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(lower, part) {
				return true
			}
		}
		return false
	}
	var message string
	switch {
	case has("vault master key is missing"):
		message = "钥匙串里没有原来的密钥，解不开已保存的账号。先找回原来的钥匙串或备份，别删本地数据。"
	case has("vault authentication failed", "invalid vault master key", "invalid encrypted vault", "invalid encrypted account"):
		message = "读不了已保存的账号。钥匙串和本地数据对不上，或数据坏了。别删现有数据。"
	case has("vault is already in use"):
		message = "另一个 YunTools 正在用这些账号。先退出那个窗口。"
	case has("vault is closed", "unlock system keychain", "system keychain backend is required"):
		message = "先解锁系统钥匙串，并允许 YunTools 访问。"
	case has("invalidsecuritytoken", "securitytokenexpired", "expiredtoken"):
		message = "临时凭证无效或过期。到「账号管理」里换一个。"
	case has("invalidaccesskeyid", "invalidaccesskey", "accesskeyidnotfound", "secretidnotfound"):
		message = "云服务认不出这个 AccessKey ID。到「账号管理」核对有没有填错、有没有启用。"
	case has("signaturedoesnotmatch", "signature mismatch", "incompletesignature"):
		message = "验证没通过。核对 AccessKey Secret 是不是和 ID 一对，电脑时间准不准。"
	case has("previous managed rule cleanup failed", "previous managed ip cleanup failed"):
		message = "新 IP 已核验，旧记录还没清掉。先刷新规则列表，看下面的权限或网络信息，再同步一次。"
	case has("forbidden", "accessdenied", "unauthorized", "nopermission", "authfailure"):
		message = "这个账号没有权限。找云账号管理员，按下面的信息对权限和资源范围。"
	case has("account credentials are required", "name, access key id and secret are required", "oss requires account", "cloud account required", "cloud account is required", "qiniu kodo requires", "cos requires", "tencent cloud requires"):
		message = "账号没填全。打开「账号管理」，填账号名称和密钥。"
	case has("unsupported provider", "当前云厂商不支持"):
		message = "这个云没有这项功能。对象存储阿里云、腾讯云、七牛都可以；白名单、域名和证书用阿里云或腾讯云。"
	case has("explicit tcp or udp protocol is required"):
		message = "选 TCP 或 UDP。"
	case has("ports must be start/end", "ports must be between 1 and 65535"):
		message = "端口写成“起始/结束”，范围 1–65535。只开 22 就填 22/22。"
	case has("invalid dns zone", "invalid certificate domain"):
		message = "域名不对。填 example.com 这种，不要带 https://。中文域名先转成 Punycode。"
	case has("invalid dns record name"):
		message = "主机记录不对。子域名填 www，根域名填 @。"
	case has("invalid dns record"):
		message = "解析记录不完整。检查域名、主机记录和记录值，记录值不能空。"
	case has("address does not match dns record type"):
		message = "地址和类型对不上。A 记录填 IPv4，AAAA 填 IPv6。"
	case has("invalid record destination"):
		message = "记录值要是域名，不要带 https:// 或路径。"
	case has("mx priority must be"):
		message = "MX 优先级填 1–50 的整数，数字越小越优先。"
	case has("unsupported dns record type"):
		message = "不支持这个记录类型。选 A、AAAA、CNAME、NS、MX、TXT、SRV 或 CAA。"
	case has("ttl out of range"):
		message = "TTL 填 1–86400 的整数，单位是秒。拿不准就填 600。"
	case has("context canceled", "context cancelled"):
		message = "已取消。刚提交过的话，先刷新列表看云端结果。"
	case has("deadline exceeded", "timeout", "timed out"):
		message = "等超时了，结果还不确定。先刷新列表。刚提交过的话，对一下云端再重试。"
	case has("network or cloud service error", "connection refused", "connection reset", "no such host", "network is unreachable", "network unavailable", "tls handshake", "dial tcp"):
		message = "网络连不上云服务。先刷新列表。刚提交过的话，对一下云端再重试。"
	case has("cannot persist managed whitelist ownership"):
		message = "保存所有权记录失败，同步停了。别删现有数据。刚改过云端的话，先刷新规则列表。"
	case has("cannot read managed whitelist ownership", "managed whitelist requires an ownership store"):
		message = "读取所有权记录失败，已停止同步。查本地数据和钥匙串，别删原数据。"
	case has("managed whitelist ownership scope changed", "managed whitelist ownership journal is invalid"):
		message = "本地受管白名单记录和当前配置对不上，已停止同步。留着原数据，对一下云端规则。要换资源就新建一条配置。"
	case has("dedicated whitelist group", "whitelist group creation outcome is uncertain"):
		message = "专用分组已经在，但不能确认是这条配置建的，不会接管，也不会删里面的 IP。先到云控制台看现有分组。"
	case has("managed security-group rule was modified", "managed rule ownership changed", "managed whitelist group metadata changed", "managed whitelist group disappeared", "managed whitelist changed during cleanup", "ambiguous duplicate whitelist group name"):
		message = "受管规则或专用分组有其他修改，同步停了。先到云控制台看规则。"
	case has("new managed security-group rule is not visible", "new managed ip is not visible", "submitted managed ip is not visible", "new managed ip disappeared", "new rule disappeared"):
		message = "新 IP 还没核到，暂停后续清理。先刷新规则列表，再同步会重新核。"
	case has("old managed rule is still visible", "old managed ip is still visible"):
		message = "新 IP 已核验，旧记录的清理尚未确认。先刷新规则列表，再同步会继续清。"
	case has("managed rds/redis whitelists require an ipv4 address"):
		message = "RDS/Redis 要填一个 IPv4，例如 203.0.113.8。安全组也可以填 IPv6。"
	case has("persist a valid whitelist configuration id before syncing"):
		message = "白名单配置还没存完整。先保存，再同步。"
	case has("appended ip not visible yet"):
		message = "已经提交，云端还没看到新规则。先刷新，不要重复添加。"
	case has("previous whitelist entry no longer present"):
		message = "加完之后，有些原有规则变了。刷新列表，看是不是有人同时在改。"
	case has("oss did not confirm deletion"):
		message = "云端没确认全部删完，部分文件可能已经删除。先刷新文件列表。"
	case has("cloud did not return the record id", "created record id unknown", "dns create response cannot establish exact ownership"):
		message = "已经提交，暂时对不上新解析记录。先刷新，别重复添加。"
	case has("source changed", "source size changed", "source modification time changed", "source differs from checkpoint", "upload checkpoint", "download size differs from pinned source"):
		message = "文件或续传记录变了，接不上。确认文件后再重新创建传输任务。"
	case has("unsafe object path", "destination contains a symbolic link", "download destination escapes"):
		message = "路径不安全，停了。换一个普通文件夹，并检查文件名。"
	case has("source must be a regular file"):
		message = "选的不是普通文件。重新选要上传的文件。"
	case has("invalid region", "bucket region differs from client region"):
		message = "地域和资源对不上。选资源实际所在地域再刷新。"
	case has("target belongs to a different account", "certificate account mismatch"):
		message = "这个资源在另一个账号下。切过去，刷新后再选。"
	case has("a single valid ip address is required"):
		message = "IP 不对。填一个地址，或用自动检测。"
	case has("public ip service"):
		message = "没检测到公网 IP。过会再试，或自己填出口 IP。"
	case has("returned invalid response", "invalid bucket pagination", "invalid object pagination", "repeated security group page token"):
		message = "云服务返回的数据读不了。先刷新列表。刚提交过的话，对一下云端再重试。"
	default:
		// The redaction placeholder does not make an otherwise English error
		// understandable; add context while preserving the sanitized details.
		withoutPlaceholder := strings.ReplaceAll(detail, "[已隐藏]", "")
		if strings.ContainsFunc(withoutPlaceholder, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			return detail
		}
		message = "出了问题，结果还不确定。留着下面的详细信息。刚提交过的话，先对一下云端。"
	}
	return message + "\n详细信息：" + detail
}

func shortenError(s string) string {
	if len(s) <= 700 {
		return s
	}
	end := 700
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end] + "…"
}
