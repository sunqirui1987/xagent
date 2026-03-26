// Package demolib 从环境变量构造 OpenAI 兼容的 llm.Provider，仅供 cmd/xagent demo 使用。
package demolib

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/llm/xaiprovider"
)

const defaultOpenAIBase = "https://api.qnaigc.com/v1/"

// ProviderFromEnv 使用 XAI_API_KEY（必填）与 OPENAI_BASE_URL（可选）创建 Provider。
// OPENAI_BASE_URL 未设置或为空白时，使用演示默认网关；若未包含 /v1/ 路径，会自动补上。
func ProviderFromEnv(ctx context.Context) (llm.Provider, error) {
	key := strings.TrimSpace(os.Getenv("XAI_API_KEY"))
	if key == "" {
		return nil, fmt.Errorf("demolib: 需要环境变量 XAI_API_KEY")
	}
	base := normalizeOpenAIBase(os.Getenv("OPENAI_BASE_URL"))
	uri := "openai-v1:base=" + base + "&key=" + key
	svc, err := openai.NewV1(ctx, uri)
	if err != nil {
		return nil, fmt.Errorf("demolib: NewV1: %w", err)
	}
	return xaiprovider.FromService(svc)
}

func normalizeOpenAIBase(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return defaultOpenAIBase
	}
	u = strings.TrimRight(u, "/")
	if strings.HasSuffix(u, "/v1") {
		return u + "/"
	}
	return u + "/v1/"
}
