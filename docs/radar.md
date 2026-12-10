# 创作雷达提醒

- `radar.go`：每天早上把创作雷达（2026-12-10 起在 Publisher 里，接口 `http://127.0.0.1:14180`）选出的选题弹进提醒气泡。配置在 `%APPDATA%\Toolbox\radar.json`（`url`、`token` = 服务端的 RADAR_PUSH_TOKEN、`acked` = 已处理的日期），含令牌，所以和 `flow.json` 一样不放进设置；暂时没有设置页，改地址或令牌直接改这个文件后重启工具箱。
- `watch` 每 10 分钟 `GET <url>/api/digest`（Bearer 令牌）；当天有选题且日期不是 `acked` 就经 `Reminder.radar` 进气泡（新的一天第一次看到时展开气泡、响提示音），悬浮球红点同其他提醒。
- 气泡（`src/bubble.ts`）「📡 今日选题」列前 3 条（标题、分数、建议形式）：「打开创作雷达」/「看全部 N 条」= `Radar.Open`（`POST <url>/api/show` 让 Publisher 显示「选题」页并记为已处理；2026-12-10 起雷达跑在 Publisher 里，没有网页了；Publisher 没开时报错、不记为已处理），「知道了」= `Radar.Ack`；记下的日期写进 `radar.json`，重启后不再弹，第二天的照常弹。
- 单测 `radar_test.go`（httptest：取到、同一天不重复、已处理后重启不再弹、第二天再弹）。2026-12-10 实测气泡显示正常。
