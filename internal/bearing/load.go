package bearing

import (
	"fmt"
	"io"
	"os"
)

// LoadFile 按路径读取并解析轴承算例，随后填充缺省值。
//
// 文件不存在、不可读、JSON 非法或字段名拼错都会返回带路径前缀的
// 错误，CLI 可以直接把它原样输出到 stderr。
func LoadFile(path string) (*Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read bearing file %s: %w", path, err)
	}
	in, err := ParseJSON(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	ApplyDefaults(in)
	return in, nil
}

// ReadFrom 从 reader 读取算例 JSON（CLI 的 stdin 场景用），随后填充缺省值。
func ReadFrom(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("cannot read bearing input: %w", err)
	}
	in, err := ParseJSON(data)
	if err != nil {
		return nil, err
	}
	ApplyDefaults(in)
	return in, nil
}

// Load 是加载入口的分发器：path 为 "-" 时从 stdin 读取，否则按文件读。
func Load(path string, stdin io.Reader) (*Input, error) {
	if path == "-" {
		return ReadFrom(stdin)
	}
	return LoadFile(path)
}
