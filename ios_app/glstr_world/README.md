# GlstrWorld iOS

对齐网页端（`front_end/content_hub`）的原生 SwiftUI App：

- 底栏：首页 / 我的（Profile）
- 首页：Trend 3×3 + Feed 2×2
- 短剧选集播放、网文短篇/长篇、漫画多集翻页
- Profile：金币、会员状态、登录注册；可改 API 地址

## 打开工程

```bash
open ios_app/glstr_world/glstr_world.xcodeproj
```

用 Xcode 选 iPhone 模拟器运行。

## 后端

先启动 API：

```bash
./bin/snow contenthub   # :8883
```

- 模拟器默认 `http://127.0.0.1:8883`
- 真机：在 Profile 页把 API 改成电脑局域网 IP，例如 `http://192.168.0.101:8883`
