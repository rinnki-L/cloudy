# Issue #641 — 播放页「律动」进度条端点变形

## 根因

`internal/app/ui_player.go` 里 `drawStreak` 的播放头光点用 `p.Fill(矩形, 圆角=d/2)` 绘制。
`p.Fill` 会把矩形的边界对齐到整数设备像素（`p.snap`），但圆角半径只按 DIP 缩放、不参与吸附；
点只有 4–5 DIP 大（1.5 倍屏下约 6–8 px），矩形边界四舍五入后宽高和半径不再匹配，
于是相邻帧里光点在圆、圆角方块、横椭圆之间变化。外层的零尺寸 `p.Shadow` 还会画出一个方形光晕，
进一步加深“方形/变形”的观感。拖动/悬停的 12 DIP knob 同样走 `p.Fill`，在动画中间值也可能出现同样的边界不匹配。

## 修复

- 新增 `fillCircle`：用 `ui.Path.Circle` + `p.FillPath` 绘制真正的圆（按屏幕缩放展平，亚像素位置也保持圆形）。
- `drawStreak` 的播放头核心点、`drawScrub` 的 knob 改用它。
- 播放头光晕的阴影盒由 0×0 改为 1×1、半径 0.5，spread 后仍是圆形光晕。
- 新增 `TestPlayheadDotIsRound`：用记录型 painter 验证 `drawStreak` 画出的播放头是一个宽高相等、圆心在播放头的圆盘；旧实现会因为没有 `FillPath` 圆盘而失败。

## 修复前后（隔离 profile，1180×780 内容，1.5× 截图）

同一脚本、同一 sample、同一进度（20s 起播）、同一设置（打开「进度条烟雾特效」）：

- `cmp-before/`、`cmp-after/`：各 14 帧播放抓图 + paused/dragged/resized。
- `cmp_before_after_7.png`：前 7 帧 before（上）/ after（下）逐帧对比。
- `cmp_dots.gif`：14 帧动画对比（上 BEFORE / 下 AFTER）。
- `cmp_dot_still_before_after.png`、`cmp_bar_strips.png`：静态放大对比。
- `cmp_dragged_dot.png`、`cmp_resized_dot.png`、`cmp_paused-full_dot.png`：拖动、窗口缩放、暂停。

白点像素测量（阈值 242，1.5× 截图）：
- before 14 帧：3×4、5×4、5×5、(6×6)×3、5×5…、5×6、5×4（形状逐帧变化）
- after 14 帧：首帧淡入 2×3，其余全部 5×5（稳定圆形）

## 验证

- `go build ./...` 通过
- `go vet ./internal/...` 通过
- `go test ./internal/app -run TestPlayheadDotIsRound -count=5` 通过
- `go run ./scripts/testshard -n 8`：仅 4 个与本改动无关的 Linux 基线失败（TestUploadQueue、TestUploadQueueRemove、TestLegacyKeyedFiles、TestLinuxNowPlayingCaptionControls），已用 HEAD 基线复跑确认同样失败；`TestTrackVisibleEntranceLifecycle` 单跑通过（并行时序抖动）。
