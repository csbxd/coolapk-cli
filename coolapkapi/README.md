# CoolapkApi-Go（逆向复刻）

这是 `github.com/XiaoMengXinX/CoolapkApi-Go` 的**逆向复刻**，用于让
MyGoolApk 可以从源码自行构建。原仓库为私有仓库，本实现不包含其源码，
而是依据下列证据重新实现：

1. MyGoolApk 全部调用点与 httptest 线协议测试（`internal/backend/live/*_test.go`）。
2. 官方发布版 `mygoolapk-0.2.13-android-arm64.apk` 中的 `libnsgo.so`：
   用 Go 1.27 `debug/gosym` 从 `.gopclntab` 恢复了 139 个函数的
   名称、文件与行号；用 `objdump` 反汇编恢复了每个函数的字符串常量
   （端点、参数名、头、错误文本、AES 密钥、设备表等）。
3. 公开的 `github.com/XiaoMengXinX/FuckCoolapkToken-iOS`
   （锁定 `9be3fa3a39937d744c56b379210ca144c6e3b8b1`）。

文件布局与原库一致（`base.go`、`request.go`、`browse.go`、`cdid.go`、
`token/token.go` 等），函数签名与行为以调用点与测试为准。

## 构建

本库被 MyGoolApk 的 `go.mod` 通过本地 `replace` 引用：

```sh
# 相对应用目录 ../../CoolapkApi-Go
```

```sh
cd CoolapkApi-Go && go build ./...
```

## 实测验证（真实服务器）

以 `-tags live` 运行 `live_probe_test.go` / `live_auth_test.go`：

- 游客：首页、热榜、搜索、话题、产品详情、帖子详情与评论、主初始化
  等公开接口均返回 200 且数据形状正确。
- 登录态（真机已登录会话，仅只读）：`checkLoginInfo` 刷新与
  `refreshToken` 轮换、未读数、三类通知、私信列表、收藏、个人资料、
  屏蔽配置（`max=40`）、通知设置均通过；`PrepareUpload` 与一次真实
  OSS PUT 上传（1×1 PNG）均通过。
- `FetchCDID`：主机表（`iuni.telecome.cn`、
  `global-iuni.checktrustworthiness.com`）、URL、头与 AES-128-CBC
  加密均按反汇编实现，但服务器对当前 payload 返回 500，payload
  JSON 形状尚未完全确认。该路径仅在会话无 CDID 时触发；登录刷新
  时 CDID 随会话下发，`EnsureCDID` 已实测可直接复用。
- `token.GetDevice` 仅用于 `X-App-Device` 头，其混淆拼接分支按
  反汇编近似实现。

## 验证

```sh
# 应用侧：全部 613 个测试通过
go tool nsgo test ./...
# Android arm64 APK 构建并在真机（PJX110）安装启动通过
sh scripts/build-android.sh
```

## 对拍（conformance）

`conformance/` 以原版二进制为 oracle：

- `manifest.txt`：从 `libnsgo.so` 的 pclntab 恢复的导出面；
  `coverage_test.go` 断言每个导出方法在本库中存在。
- `probe_test.go`（`-tags live`）：以固定场景记录本库的请求转录。
- `scripts/oracle-phone.sh`：在真机安装原版 APK、开启调试日志后
  抓取其 `diagnostic.log` 中的 `api:` 请求，再恢复本地构建。
- `scripts/diff_transcripts.py`：对比两份转录。

实测（2027-01-02）：原版冷启动的 `/main/init`、`/page/dataList`、
`/main/indexV8` 与本库转录完全一致（方法、路径、HTTP 200）。

## 二进制对照库评估（未建成）

曾评估用 purego + Go ABI trampoline 直接调用 `libnsgo.so` 的纯函数
（`cdidEncodeField` 等）做逐字节对拍，结论为不可行：

- Go 汇编器禁止用户代码直接访问 R28（g 寄存器），trampoline 无法
  在宿主 Go 程序中设置；
- 宿主 glibc 无法 dlopen bionic 链接的 Android `.so`；
- 即使在 Android 上 dlopen，Go 运行时未初始化（`_start` 不执行），
  依赖运行时的函数仍不可调用。

故采用请求级对拍（`conformance/`）+ 反汇编常量核对的方案。
