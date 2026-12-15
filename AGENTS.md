# AGENTS.md

本文件是给编码代理（以及接手的人）的硬性约定。与 README 里的说明冲突时，
以本文件为准。

## 交付流程：改完必须走完三步

**任何一次代码修改，做完后都要立刻执行下面三步，不要攒、不要等确认。**
这条规则来自反复出现的返工：改了源码却没重新打包，装机后的应用还是旧行为，
排查方向被带偏到缓存和版本号上。

### 1. 构建前端（只有改了 frontend/ 才需要单独做）

`scripts/oem-build-lite.sh` 现在会自己判断 `frontend/dist` 是否过期并重编
（步骤 0.5），所以绝大多数情况**不需要**手动 `npm run build`。
只有一种情况例外：你刚改完紧接着打包，而打包脚本因为 mtime 精度判定为
「已是最新」——此时用 `FRONTEND_FORCE=1` 强制重编。

验证前端产物里确实有你这次的改动，最可靠的办法是直接 grep 打包产物：

```bash
grep -o "你新增的字符串" cmd/desktop/build/bin/国研智研体.app/Contents/Resources/web/assets/*.js
```

### 2. 打包

```bash
bash scripts/oem-build-lite.sh
```

产物在 `cmd/desktop/build/bin/`：`国研智研体.app` 与 `国研智研体-<版本>-<平台>.zip`。

部署到 `dist_install/` 时**先备份再用 ditto 覆盖**（保留签名与扩展属性）：

```bash
BK="dist_install/_backup_$(date +%Y%m%d-%H%M%S)"
[ -d dist_install/国研智研体.app ] && mkdir -p "$BK" && mv dist_install/国研智研体.app "$BK"/
ditto cmd/desktop/build/bin/国研智研体.app dist_install/国研智研体.app
```

### 3. 提交并推送

```bash
git add -A
git commit -m "<type>(<scope>): <中文说明>"
git -c http.version=HTTP/1.1 push origin main
```

推送必须带上 `-c http.version=HTTP/1.1`：这台机器上 HTTP/2 会报
`Error in the HTTP2 framing layer` 而失败。

提交信息写清楚**根因**，不要只写现象。例如
「漏传 :visible 导致弹窗永不挂载」比「修复弹窗不显示」有用得多——
下次有人看到同一个现象能直接搜到。

## 验证的优先级

按可信度从高到低：

1. **从编译产物里提取**，而不是只读源码。例：核对 i18n 覆盖率时，直接从
   `dist/assets/*.js` 里正则抽取 `t("x.y")` 字面量，再比对语言文件的键集。
   源码扫描会漏掉拼接生成的键。
2. **跑一遍真实命令**并贴出输出。改 shell 脚本就实际执行那段逻辑；
   改构建脚本就用两种状态各跑一次（需要重编 / 不需要重编）。
3. 类型检查。注意 `vue-tsc` 的边界：**缺少必填 prop 不会报错**
   （已实测 EXIT=0），这类缺陷只能靠与参考实现逐个 prop 比对或实际点击发现。

## 已知的坑

- `scripts/oem-build-lite.sh` 不构建前端，它消费既有的 `frontend/dist`。
  步骤 0.5 会自动判断，但 mtime 判定在「刚 build 完立刻改代码」的窗口里可能漏判。
- 桌面端静态资源打在 Go 二进制里（`cmd/desktop` 的 embed），
  改了前端只要没重新打包，正在运行的实例就不会变；**必须完全退出应用再重开**，
  macOS 的 Wails 应用通常不会自动切换到新启动的实例。
- 后端启动日志在 `~/Library/Application Support/国研智研体/logs/boot.log`，
  里面的启动时间可以用来判断当前运行的到底是哪一版。
