# HDU Course 个人版

基于 [cr4n5/HDU-KillCourse](https://github.com/cr4n5/HDU-KillCourse) 修改。请遵守学校选课规定。仅在自己信任的账号和设备上运行，勿分享控制链接、二维码或课程文件。

## Windows

1. 把 hdu.exe 放进自己的独立目录，双击运行，保持窗口打开。
2. 复制窗口里的完整临时链接到本机浏览器，点击「钉钉扫码」并用钉钉确认，或点击「账号密码登录」选择统一身份认证或正方教务系统。刷新页面后请从窗口重新复制链接。
3. 「课程配置」里检查学年和学期。加载课程可更新目录并生成 Excel，搜索教学班后点击「加入配置」并保存。首次读取需要教务开放任务落实查询。
4. 核对课程与操作后点「开始任务」。**1 是选课，0 是退课**，不操作的课程请删除该行。蹲课只处理 1。普通模式按北京时间执行，时间留空或已过会立即执行。
5. 「停止」会取消尚未完成的任务，已提交的选退课无法撤回，请到教务系统核对结果。「注销」丢弃本机会话。Ctrl+C 退出程序。

界面仅绑定 127.0.0.1 的随机端口。临时链接相当于本次控制凭证，勿把控制台输出重定向到公共日志。拥有同一系统账号权限的进程可通过 CLI 控制程序。

## Linux 无头运行

下载与机器架构匹配的文件。以下示例使用 AMD64，ARM64 将文件名改为 hdu-linux-arm64。

```sh
mkdir -p ~/.local/bin ~/.local/share/hdu ~/.config/systemd/user
install -m 700 hdu-linux-amd64 ~/.local/bin/hdu
cd ~/.local/share/hdu
~/.local/bin/hdu serve --headless
```

在同一系统用户的另一终端运行 `~/.local/bin/hdu login` 扫码。无头模式不启动 Web 服务。通过 SSH 登录后也能使用 CLI。

如使用 systemd，请先退出手动运行的实例，在下载目录执行以下命令。

```sh
install -m 600 hdu.service ~/.config/systemd/user/hdu.service
systemctl --user daemon-reload
systemctl --user enable --now hdu.service
```

服务随用户会话启动。服务重启后需要重新登录。退出 SSH 后是否保留服务取决于服务器的用户会话策略。

## Agent 调用

使用和服务相同的系统用户。Windows 下把 hdu 换成 .\hdu.exe，Linux 下可用 ~/.local/bin/hdu。查询命令在末尾加 --json 输出单行 JSON。成功退出码为 0，调用失败为 1，并返回 error。

| 命令 | 含义 |
| --- | --- |
| hdu login | 在终端展示二维码并等待扫码。也可以用 hdu login cas 学号 或 hdu login newjw 学号，密码只在交互终端隐藏输入 |
| hdu status --json | 查看 authenticated、task、last_error、memory_mb 和最近日志 |
| hdu config --json | 读取 config 对象，课程顺序与保存顺序一致 |
| hdu save --json | 标准输入传入完整配置对象本身，不带外层 config 键。参考 config.example.json |
| hdu schedule --json | 按已配置学年学期读取个人课表，对应页面「我的课表」，不依赖全校课程目录 |
| hdu refresh --json | 登录后请求更新课程目录 |
| hdu courses --json | 读取已加载的 courses.items，未加载时 courses 为 null |
| hdu doctor --json | 对教务首页发一次 HEAD 请求，显示连接耗时（含域名解析）、响应耗时和 HTTP 状态码 |
| hdu start --json | 按已保存配置运行，会执行真实选退课，调用前请核对配置 |
| hdu stop --json | 停止任务并保留会话 |
| hdu logout --json | 停止任务并清除本机会话 |

login --json、refresh 和 start 返回 accepted 仅表示已受理。login --json 不向 Agent 输出二维码，用户可在另一终端运行 hdu login 查看当前二维码。请轮询 status，等 task 为空，再检查 last_error、authenticated 和日志。停止、网络异常或提交结果不明时，请先人工核对，勿自动重新提交。

配置与缓存位于服务工作目录。旧 config.json 在首次加载时自动去除旧账号密码、Cookie 和邮件密码，保留普通配置。旧版日志及备份不会自动删除，曾使用旧程序请及时更换密码和邮件授权码。未启用系统凭证库。使用邮件通知需配置支持 TLS 465 和 PLAIN 认证的服务，使用界面或 hdu start --smtp 手动输入授权码。

## 从源码构建

使用 Go 1.23.4 或更新版本。在仓库根目录执行 `go build -trimpath -ldflags="-s -w" -o hdu ./cmd/HDU-KillCourse`。Windows 输出名改成 hdu.exe。运行 `go test ./...` 验证本地模拟服务和配置迁移。

[Apache License 2.0](./LICENSE)
