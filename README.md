# DLsiteTools

独立的 DLsite 公开商品浏览桌面应用。读取公开商品页，无需登录，不含已购列表。

## 功能

- 站点：成人同人、全年龄同人、商业、电子书、女性向、全年龄游戏
- 分类：新作、发售日历、发售预告、排行、搜索、番号查询、社团作品
- 作品详情、样张预览、复制番号、用浏览器打开官网
- 封面防社死模糊
- 代理：系统代理、自定义 `http` / `socks5`、直连
- 启动时检查 GitHub Release，确认后自动下载并替换程序

首次启动需确认年满 18 岁。默认站点是成人同人 `maniax`。

## 作者

兴兴

## 数据

配置和缓存写在 `%AppData%\DLsiteTools`：

- `network.json`：代理设置
- `dlsite_lists.json`：列表缓存
- `dlsite_products.json`：详情缓存
- `parse-miss/`：页面解析失败时留下的样本

与 SteamTools 的数据目录分开，两个应用可以同时运行。

## 开发

```
wails dev
wails build
```

产物是 `build/bin/DLsiteTools.exe`。

Go 测试：`go test ./...`

前端测试：在 `frontend` 目录运行 `npm test`。

## 工作流

- 推送到 `main` 或打开 Pull Request 时，GitHub Actions 会跑 Go 测试、前端测试，并编译 Windows 程序。
- 推送 `v*` tag 时，会创建 GitHub Release，并附上 `DLsiteTools.exe` 和 `SHA256SUMS`。程序会读取这个 Release 做自动更新。

```
git tag v0.1.1
git push origin v0.1.1
```

