# #779 侧栏隐藏动效证据

环境：Linux (KDE Plasma/Wayland)，隔离 profile（`CLOUDY_MCP_PROFILE`），Cloudy 从当前工作树构建。
主界面为 1200×900 的 `ui.NewTester` 录像（60 fps），侧栏含 12 个歌单的测试档案；隔离 profile 的实际应用截图用于确认复现和设置持久化。

## 录像（60 fps，m0 = 动效关闭，m1 = 精简，m2 = 完整）

- `before-m0.mp4` / `before-m1.mp4` / `before-m2.mp4`：main 基线。隐藏「排行榜」时整段侧栏被重建，条目瞬间跳变（m1/m2）；依次还包含显示回来、隐藏/显示「收藏的歌单」、折叠/展开「我的歌单」、连续隐藏/显示。
- `after-m0.mp4` / `after-m1.mp4` / `after-m2.mp4`：修复后同样的事件。隐藏条目从原位置淡出并收起自己的高度，其余条目沿 `rowClose` 曲线平滑补位；显示时反向让出空间；动效关闭时即时完成。

## 隔离 profile 截图

- `before-actual-sidebar.png` / `before-actual-full.png`：main 基线，隐藏「排行榜」前（隔离 profile）。
- `before-actual-hidden.png`：main 基线，隐藏后瞬间跳变。
- `after-actual-initial.png`：修复后，隐藏前。
- `after-actual-hidden.png`：修复后，通过设置页隐藏「排行榜」后的最终位置（其余条目已补位）。
- `actual-before.mp4`：隔离 profile 的 before 帧（截图为 5 帧的幻灯片，不是 60 fps 动效录像；共享 CI 桌面的 KWin 窗口捕获无法稳定刷新云音乐窗口，60 fps 录像由上方的 `ui.NewTester` 驱动真实 view 得到）。
