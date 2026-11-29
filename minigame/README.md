# minigame

基于本机 **Cocos Creator 3.3.2** Empty(2D) 模板搭建的工程，可直接发布微信小游戏。

## 工程信息

| 项 | 值 |
|----|----|
| 引擎 | Cocos Creator 3.3.2 |
| 模板 | Empty(2D) |
| 设计分辨率 | 720 × 1280（竖屏） |
| 入口场景 | `assets/scene/main.scene` |
| 示例脚本 | `assets/scripts/HelloWorld.ts` |

## 打开项目

若编辑器未打开，执行：

```bash
/Applications/CocosCreator/Creator/3.3.2/CocosCreator.app/Contents/MacOS/CocosCreator \
  --project "$(cd "$(dirname "$0")" && pwd)" --nologin
```

或在 Cocos Dashboard → 添加项目 → 选择本目录。

## 发布微信小游戏

1. 菜单：**项目 → 构建发布**
2. 发布平台选择 **微信小游戏**（本机 Creator 已启用 `wechatgame` 插件）
3. 填写 AppID
4. 构建后用微信开发者工具打开 `build/wechatgame`

## 说明

`library/`、`temp/`、`local/`、`build/` 为编辑器生成目录，已加入 `.gitignore`。
