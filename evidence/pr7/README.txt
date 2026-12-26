Issue #783 桌面歌词排版证据（隔离 profile，CLOUDY_MCP_PROFILE，已登出、静音）

- default-before.png / default-after.png：默认排版，前后逐像素相同（sha256 相同）。
- split-before.png / split-after.png：左右分离开关前后，译文从原文下方移到右侧。
- next-before.png / next-after.png：有译文时也预告下一句开关前后，译文下方多出下一句。
- *-before-after.png：每组上下拼接的对比图。
- settings-rows.png：设置 → 歌词 → 桌面 中的两个新开关。

截图窗口是 920 DIP 宽的桌面歌词，屏幕缩放 1.5，PNG 为 1380 px 宽。测试曲为本地 FLAC，内嵌双语 LRC。
