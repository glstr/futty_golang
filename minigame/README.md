# minigame

基于本机 **Cocos Creator 3.3.2** Empty(2D) 模板搭建的工程，可直接发布微信小游戏。

## 工程信息

| 项 | 值 |
|----|----|
| 引擎 | Cocos Creator 3.3.2 |
| 模板 | Empty(2D) |
| 设计分辨率 | 720 × 1280（竖屏） |
| 入口场景 | `assets/scene/main.scene` |
| 大堂 UI | `assets/scripts/ui/Hall.ts`（`main.scene` 根下 `Hall` 节点已挂载） |
| 规则 / 存档 | `assets/scripts/day/`、`assets/scripts/save/`（键 `daming-xianling-v1`） |

## 打开项目

若编辑器未打开，执行：

```bash
/Applications/CocosCreator/Creator/3.3.2/CocosCreator.app/Contents/MacOS/CocosCreator \
  --project "$(cd "$(dirname "$0")" && pwd)" --nologin
```

或在 Cocos Dashboard → 添加项目 → 选择本目录。

预览：打开 `main.scene` 后点预览。`Hall` 会在运行时自建 Canvas，展示日序 / 时辰 / 行动点 / 四维 / 家资 / 待办，以及早堂、中堂、日结三个页签。

若场景里丢失了 `Hall` 组件：在场景根下新建空节点 → 添加组件 `Hall`（脚本在 `assets/scripts/ui/Hall.ts`）。

## 规则单测（无需 Creator）

```bash
cd rules-runner && npm test
```

## 发布微信小游戏

1. 菜单：**项目 → 构建发布**
2. 发布平台选择 **微信小游戏**（本机 Creator 已启用 `wechatgame` 插件）
3. 填写测试 AppID（本票不上架）
4. 构建后用微信开发者工具打开 `build/wechatgame`
5. 首日路径：点卯 → 比较 → 过堂鼓 → 放告 → 过堂鼓 → 日结

## 说明

`library/`、`temp/`、`local/`、`build/` 为编辑器生成目录，已加入 `.gitignore`。本票不接登录与广告。
