# bpfo-kin

bpfo-kin 是滚动轴承缺陷特征频率核算命令行工具。用户以 JSON 给出轴转速、滚动体数 Z、节圆直径 Pd、滚动体直径 Bd 与接触角 β，工具按无滑动运动学公式核算外圈通过频率 BPFO、内圈通过频率 BPFI、保持架频率 FTF 与滚动体自旋频率 BSF，并给出转频边带、特征周期与每转脉冲数。外圈固定时 BPFI 恒大于 BPFO；切换固定环后 BPFO 与 BPFI 的取值互换。它是轴承运动学内核核算，不做振动烈度分级，也不做状态检修工作流，转子不平衡响应请参考 Jeffcott 类工具。

## 用法

```text
go run . freqs example/6205.json
```

`freqs` 打印四个特征频率（单位 Hz）、转频对照、边带、周期表与每转脉冲数。`example/6205.json` 是预置的深沟球轴承算例（6205 外形尺寸的典型几何，1800 rpm，外圈固定），其中 BPFI 应大于 BPFO。其它子命令：

```text
bpfo-kin check <算例.json>                 核验交叉规则（转速加倍 / 滚动体数加倍 / 接触角余弦项 / 内外圈符号）
bpfo-kin sweep <算例.json> <终止角> [步数]   接触角从 0 度扫到终止角，观察余弦项对频率的影响
bpfo-kin rings <算例.json>                 外圈固定 vs 内圈固定对照
bpfo-kin validate <算例.json>              只做物理校验，打印几何汇总
bpfo-kin model <型号> [rpm]                按预置型号出算例（如 6205、6306）
bpfo-kin models                           列出预置轴承型号目录
bpfo-kin harmonics <算例.json> [阶数]       打印四频的整数倍谐波列
bpfo-kin version / help
bpfo-kin -http :8080                        启动 HTTP 核算服务（/api/freqs）
```

### HTTP 服务

`bpfo-kin -http :8080` 启动后提供：

- `GET /health` 健康检查；
- `POST /api/freqs` 接收与 CLI 相同的轴承算例 JSON，返回 BPFO/BPFI/FTF/BSF 与转频边带；
- `POST /api/rings` 返回外圈固定与内圈固定两组频率对照。

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/6205.json | bpfo-kin freqs -
```

### 算例格式

`example/6205.json` 可直接运行：

```json
{
  "name": "6205 deep groove ball bearing",
  "shaft_speed_rpm": 1800,
  "ball_count": 9,
  "pitch_diameter": 39.0,
  "ball_diameter": 7.94,
  "contact_angle_deg": 0,
  "fixed_ring": "outer"
}
```

- `shaft_speed_rpm`：轴转速，单位 rpm，必须为正。
- `ball_count`：滚动体数 Z，必须 ≥ 3。
- `pitch_diameter` / `ball_diameter`：节圆直径与滚动体直径，同一长度单位，必须满足 Bd < Pd。
- `contact_angle_deg`：接触角 β（度），缺省 0，必须在 [0, 90] 区间且 |cos β| ≤ 1。
- `fixed_ring`：固定环，`outer`（缺省）或 `inner`。
- 长度单位只要一致即可（毫米/英寸皆可），公式只依赖比值 Bd/Pd。

## 关键约定

- 无滑动假设下的标准运动学公式：

  ```
  X    = (Bd/Pd) · cos β
  BPFO = (Z/2) · fr · (1 − X)         外圈固定
  BPFI = (Z/2) · fr · (1 + X)
  FTF  = (fr/2) · (1 − X)
  BSF  = fr · (Pd/(2·Bd)) · (1 − X²)
  ```

- 转速按 rpm ÷ 60 换算为 Hz 后进入公式；输出全部为 Hz。
- 内圈固定时 BPFO 与 BPFI 交换符号（内圈通过频率取 1−X，外圈通过频率取 1+X）；FTF 与 BSF 与固定环无关。
- 交叉规则（`check` 子命令可自查）：转速加倍 ⇒ 四频全部加倍；滚动体数加倍 ⇒ BPFO/BPFI 加倍而 FTF/BSF 不变；接触角平移 ⇒ 余弦项必须反映到频率；内外圈互换 ⇒ BPFO 与 BPFI 交换。
- 边带按 fr ± BPFO 给出：上边带 BPFO + fr，下边带 |BPFO − fr|。

## 失败行为

转速 ≤ 0、滚动体数 < 3、Bd ≥ Pd、接触角使 |cos β| > 1、JSON 非法、字段名拼错、文件不存在，一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . freqs example/6205.json
```

## 目录

- `internal/bearing/` — 输入模型、JSON 解析、物理校验与预置型号目录
- `internal/kinematics/` — 四条运动学公式、交叉规则核验、谐波与谱线渲染
- `internal/cli/` — 子命令分发与错误输出
- `example/` — 离线小算例
