# bpfo-kin：Go 编写的滚动轴承缺陷特征频率核算命令行工具，带 HTTP 核算 API

bpfo-kin 读入轴转速、滚动体数 Z、节圆直径 Pd、滚动体直径 Bd 与接触角 β（JSON），按无滑动运动学公式核算外圈通过频率 BPFO、内圈通过频率 BPFI、保持架频率 FTF 与滚动体自旋频率 BSF，并给出转频边带、周期与每转脉冲数。

## 构建 / 运行 / 测试

```text
go build ./...
go run . freqs example/6205.json
go test ./...
```

其他子命令见项目 `README.md`：`check`、`sweep`、`rings`、`validate`、`model`、`models`、`harmonics`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
