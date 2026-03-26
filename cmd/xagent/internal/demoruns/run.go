// Package demoruns 注册并运行 xagent demo 内置中文示例 crew（与 cmd/xagent 同目录，仅供该命令使用）。
package demoruns

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/crew"
	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

// Options 控制示例运行的模型与日志。
type Options struct {
	Model   xai.Model
	Verbose bool
	// Stream 为 true 时使用 LLM 流式输出；模型文本增量打印在 stdout，[xagent] 与工具信息在 stderr。
	Stream bool
}

var demos = map[string]func(llm.Provider, Options) *crew.Crew{
	"hierarchical_lead":         crewHierarchicalLead,
	"hierarchical_short_drama": crewHierarchicalShortDrama,
	"selective_context":         crewSelectiveContext,
	"sequential_two_agents":     crewSequentialTwoAgents,
	"starter":                   crewStarter,
}

// Names 返回已注册示例 id（字典序）。
func Names() []string {
	out := make([]string, 0, len(demos))
	for k := range demos {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Has 报告 name 是否为已注册示例。
func Has(name string) bool {
	_, ok := demos[name]
	return ok
}

// Run 执行指定示例并在 stdout 打印聚合输出。
func Run(ctx context.Context, p llm.Provider, name string, opt Options) error {
	fn, ok := demos[name]
	if !ok {
		return fmt.Errorf("demoruns: 未知示例 %q", name)
	}
	c := fn(p, opt)
	c.Provider = p
	c.Model = opt.Model
	c.Verbose(opt.Verbose)
	c.Loop.Stream = opt.Stream
	c.Loop.Callbacks = mergeLoopCallbacks(streamConsoleCallbacks(opt.Stream), c.Loop.Callbacks)
	out, err := c.Kickoff(ctx)
	if err != nil {
		return err
	}
	_ = out
	fmt.Fprintln(os.Stderr, "[xagent] demo 全部任务完成（正文见上方 stdout：「现在是…智能体：」分段）")
	return nil
}

func streamConsoleCallbacks(streaming bool) *llm.LoopCallbacks {
	return &llm.LoopCallbacks{
		LLMRequestStart: func(ctx context.Context, round int, agent string) {
			_ = ctx
			label := agent
			if label == "" {
				label = "智能体"
			}
			fmt.Fprintf(os.Stderr, "[xagent] LLM round %d\n", round)
			fmt.Fprintf(os.Stdout, "\n现在是「%s」智能体：", label)
		},
		TextDelta: func(ctx context.Context, round int, agent string, delta string) {
			_ = ctx
			_ = round
			_ = agent
			if !streaming || delta == "" {
				return
			}
			fmt.Fprint(os.Stdout, delta)
			_ = os.Stdout.Sync()
		},
		AssistantText: func(ctx context.Context, round int, agent string, text string) {
			_ = ctx
			_ = round
			_ = agent
			if streaming {
				return
			}
			fmt.Fprint(os.Stdout, text)
		},
		ToolCallStart: func(ctx context.Context, round int, agent string, call xai.ToolUse) {
			_ = ctx
			fmt.Fprintf(os.Stderr, "[xagent] 「%s」调用工具 %q id=%s (round %d)\n", agent, call.Name, call.ID, round)
		},
		ToolCallEnd: func(ctx context.Context, round int, agent string, call xai.ToolUse, result json.RawMessage, runErr error) {
			_ = ctx
			if runErr != nil {
				fmt.Fprintf(os.Stderr, "[xagent] 工具 %q 错误: %v\n", call.Name, runErr)
				return
			}
			fmt.Fprintf(os.Stderr, "[xagent] 工具 %q 已返回（智能体 %s）\n", call.Name, agent)
		},
		AssistantFinal: func(ctx context.Context, agent string, text string) {
			_ = ctx
			_ = agent
			_ = text
			fmt.Fprintln(os.Stdout, "")
			fmt.Fprintln(os.Stderr, "[xagent] 本轮 LLM 步骤结束")
		},
	}
}

func mergeLoopCallbacks(primary, secondary *llm.LoopCallbacks) *llm.LoopCallbacks {
	if primary == nil {
		return secondary
	}
	if secondary == nil {
		return primary
	}
	return &llm.LoopCallbacks{
		LLMRequestStart: func(ctx context.Context, round int, agent string) {
			if primary.LLMRequestStart != nil {
				primary.LLMRequestStart(ctx, round, agent)
			}
			if secondary.LLMRequestStart != nil {
				secondary.LLMRequestStart(ctx, round, agent)
			}
		},
		AssistantText: func(ctx context.Context, round int, agent string, text string) {
			if primary.AssistantText != nil {
				primary.AssistantText(ctx, round, agent, text)
			}
			if secondary.AssistantText != nil {
				secondary.AssistantText(ctx, round, agent, text)
			}
		},
		TextDelta: func(ctx context.Context, round int, agent string, delta string) {
			if primary.TextDelta != nil {
				primary.TextDelta(ctx, round, agent, delta)
			}
			if secondary.TextDelta != nil {
				secondary.TextDelta(ctx, round, agent, delta)
			}
		},
		ToolCallStart: func(ctx context.Context, round int, agent string, call xai.ToolUse) {
			if primary.ToolCallStart != nil {
				primary.ToolCallStart(ctx, round, agent, call)
			}
			if secondary.ToolCallStart != nil {
				secondary.ToolCallStart(ctx, round, agent, call)
			}
		},
		ToolCallEnd: func(ctx context.Context, round int, agent string, call xai.ToolUse, result json.RawMessage, runErr error) {
			if primary.ToolCallEnd != nil {
				primary.ToolCallEnd(ctx, round, agent, call, result, runErr)
			}
			if secondary.ToolCallEnd != nil {
				secondary.ToolCallEnd(ctx, round, agent, call, result, runErr)
			}
		},
		LLMGenError: func(ctx context.Context, round int, agent string, err error) {
			if primary.LLMGenError != nil {
				primary.LLMGenError(ctx, round, agent, err)
			}
			if secondary.LLMGenError != nil {
				secondary.LLMGenError(ctx, round, agent, err)
			}
		},
		AssistantFinal: func(ctx context.Context, agent string, text string) {
			if primary.AssistantFinal != nil {
				primary.AssistantFinal(ctx, agent, text)
			}
			if secondary.AssistantFinal != nil {
				secondary.AssistantFinal(ctx, agent, text)
			}
		},
		StepError: func(ctx context.Context, err error) {
			if primary.StepError != nil {
				primary.StepError(ctx, err)
			}
			if secondary.StepError != nil {
				secondary.StepError(ctx, err)
			}
		},
	}
}

func loopSequential() llm.LoopConfig {
	return llm.LoopConfig{
		MaxToolRounds:  8,
		HasTemperature: true,
		Temperature:    0.2,
	}
}

func loopHierarchical() llm.LoopConfig {
	return llm.LoopConfig{
		MaxToolRounds:  16,
		HasTemperature: true,
		Temperature:    0.2,
	}
}

func crewStarter(p llm.Provider, opt Options) *crew.Crew {
	_ = p
	echo := tools.Tool{
		Name:        "echo",
		Description: "将传入的参数原文回显为 JSON，用于连通性自检。",
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			return args, nil
		},
	}
	ag := &crew.Agent{
		Role:      "助手",
		Goal:      "按用户要求调用工具并完成简短回复。",
		Backstory: "你负责验证 API 与工具链路是否可用。",
		Tools:     []tools.Tool{echo},
	}
	return &crew.Crew{
		Agents: []*crew.Agent{ag},
		Tasks: []*crew.Task{
			{
				Description:    "请使用 echo 工具，向参数 message 传入字符串 \"hello xagent\"，并在最终回复中用一句话确认工具已执行。",
				ExpectedOutput: "一句中文确认，并体现 echo 的返回内容。",
				Agent:          ag,
			},
		},
		Process: crew.Sequential,
		Loop:    loopSequential(),
	}
}

func crewSequentialTwoAgents(p llm.Provider, opt Options) *crew.Crew {
	_ = p
	outliner := &crew.Agent{
		Role:      "要点整理员",
		Goal:      "把主题拆成清晰、可执行的要点列表。",
		Backstory: "偏好条理分明、条目式输出。",
	}
	writer := &crew.Agent{
		Role:      "撰稿人",
		Goal:      "在引用已有材料的前提下写成连贯短文。",
		Backstory: "使用自然、易懂的中文。",
	}
	t1 := &crew.Task{
		Description:    "针对 Go 语言中的 goroutine：列出 3～5 条中文要点（每条一行，可加简要说明），帮助读者建立整体认识。",
		ExpectedOutput: "编号或项目符号列表，中文。",
		Agent:          outliner,
	}
	t2 := &crew.Task{
		Description:    "根据上一任务列出的要点，写一段 200 字以内的中文短文，向初学者介绍 goroutine 是什么、为何有用，语气友好。",
		ExpectedOutput: "一段连贯中文短文。",
		Agent:          writer,
	}
	return &crew.Crew{
		Agents:  []*crew.Agent{outliner, writer},
		Tasks:   []*crew.Task{t1, t2},
		Process: crew.Sequential,
		Loop:    loopSequential(),
	}
}

func crewSelectiveContext(p llm.Provider, opt Options) *crew.Crew {
	_ = p
	worker := &crew.Agent{
		Role:      "执行者",
		Goal:      "按任务说明产出中文结果。",
		Backstory: "你会严格遵守任务中对上下文的约束。",
	}
	t0 := &crew.Task{
		Description:    "任务 A：用一句话（中文）描述「云计算中的区域 Region」是什么，并包含标记词 REGION_A。",
		ExpectedOutput: "一句中文，含 REGION_A。",
		Agent:          worker,
	}
	t1 := &crew.Task{
		Description:    "任务 B：用一句话（中文）描述「可用区 AZ」是什么，并包含标记词 AZ_B（不要重复任务 A 的句子）。",
		ExpectedOutput: "一句中文，含 AZ_B。",
		Agent:          worker,
	}
	t2 := &crew.Task{
		Description:    "任务 C：请只根据任务 A 的结论，用两三句话中文说明 Region 概念对新手的意义；不要引用任务 B 中出现的标记词 AZ_B，也不要复述任务 B 的内容。",
		ExpectedOutput: "两到三句中文，仅依据任务 A。",
		Agent:          worker,
		Context:        []*crew.Task{t0},
	}
	return &crew.Crew{
		Agents:  []*crew.Agent{worker},
		Tasks:   []*crew.Task{t0, t1, t2},
		Process: crew.Sequential,
		Loop:    loopSequential(),
	}
}

func crewHierarchicalLead(p llm.Provider, opt Options) *crew.Crew {
	_ = p
	lead := &crew.Agent{
		Role:      "项目负责人",
		Goal:      "协调专家完成与 Go context.Context 相关的说明材料。",
		Backstory: "你通过委派工具分配子任务，整合高质量产出。",
	}
	researcher := &crew.Agent{
		Role:      "调研员",
		Goal:      "梳理 context.Context 的概念 cancel、deadline、传值方式等。",
		Backstory: "偏技术准确性，输出结构化要点，中文。",
	}
	writer := &crew.Agent{
		Role:      "撰稿人",
		Goal:      "把调研结论改写成面向新手的简短说明。",
		Backstory: "语言通俗，避免堆砌术语。",
	}
	return &crew.Crew{
		Manager: lead,
		Agents:  []*crew.Agent{lead, researcher, writer},
		Tasks: []*crew.Task{
			{
				Description:    "请调研员完成：总结 Go 标准库 context.Context 的核心概念（如取消、截止时间、父子关系）以及 WithCancel / WithTimeout 等典型用法，用中文要点列出。",
				ExpectedOutput: "结构化中文要点。",
				Agent:          researcher,
			},
			{
				Description:    "请撰稿人依据调研结论，写一段 250 字以内的中文说明，帮助新手理解何时以及为何要用 context，并各举一例「该用」与「不该滥用」的场景。",
				ExpectedOutput: "一段中文说明。",
				Agent:          writer,
			},
		},
		Process: crew.Hierarchical,
		Loop:    loopHierarchical(),
	}
}

// crewHierarchicalShortDrama：层级短剧班底——总导演 + 编剧（题材脉搏 + 加权合并）+ 现场执导（片长精剪），演示多工具与单工具委派。
func crewHierarchicalShortDrama(p llm.Provider, opt Options) *crew.Crew {
	_ = p
	_ = opt

	toolGenrePulse := tools.Tool{
		Name:        "get_genre_pulse",
		Description: "根据短剧题材名返回模拟「题材脉搏」：heat_index（0–100）、logline 一句话梗概、platform_note 平台风向备注。",
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			var in struct {
				Genre string `json:"genre"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return nil, err
			}
			genre := in.Genre
			if genre == "" {
				genre = "未定题材"
			}
			out := map[string]any{
				"genre":         genre,
				"heat_index":    78,
				"logline":       "灰姑娘职场逆袭 + 契约婚姻，反转密集。",
				"platform_note": "演示用固定返回值，真实环境可对接榜单或内部选题库",
			}
			return json.Marshal(out)
		},
	}
	toolMergeScore := tools.Tool{
		Name:        "merge_score",
		Description: "合并两个整数得分：计算 a + b，用于题材热度加权、加成分叠加等。",
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			var in struct {
				A int `json:"a"`
				B int `json:"b"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return nil, err
			}
			return json.Marshal(map[string]int{"combined": in.A + in.B})
		},
	}
	toolCutRuntime := tools.Tool{
		Name:        "cut_runtime",
		Description: "片长时间精剪：输入粗剪总秒数 a 与必须删掉的冗余秒数 b，返回 remaining_seconds = a - b。",
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			var in struct {
				A int `json:"a"`
				B int `json:"b"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return nil, err
			}
			return json.Marshal(map[string]int{"remaining_seconds": in.A - in.B})
		},
	}

	director := &crew.Agent{
		Role:      "总导演",
		Goal:      "把控短剧整体节奏与交付顺序，把选题脉搏、剧本加权交给编剧，把片长精剪交给现场执导，最后用中文收束结论。",
		Backstory: "你不直接调片厂工具，而是通过委派把「题材调研+分数合并」交给编剧，把「删时长」交给现场执导。",
	}
	writer := &crew.Agent{
		Role:      "编剧",
		Goal:      "用 get_genre_pulse 摸清题材脉搏，用 merge_score 叠加热度与加成分，用中文把选题说明白。",
		Backstory: "你手握 get_genre_pulse 与 merge_score：先_pulse 再_merge，让读者听得懂这集卖点。",
		Tools:     []tools.Tool{toolGenrePulse, toolMergeScore},
	}
	fieldDirector := &crew.Agent{
		Role:      "现场执导",
		Goal:      "只用 cut_runtime 做粗剪到可播时长的减法决策，并用中文交代还剩多少秒。",
		Backstory: "你只关心镜头节拍与成片的可播秒数，不碰题材与剧本工具。",
		Tools:     []tools.Tool{toolCutRuntime},
	}

	return &crew.Crew{
		Manager: director,
		Agents:  []*crew.Agent{director, writer, fieldDirector},
		Tasks: []*crew.Task{
			{
				Description:    "第一项：委派给「编剧」。先对题材「都市甜宠」调用 get_genre_pulse，再把返回的 heat_index 与整数 15 用 merge_score 合并，最后用几句中文汇报题材脉搏与合并后的 combined 分。",
				ExpectedOutput: "中文说明题材、梗概要点、heat_index 与合并分 combined。",
				Agent:          writer,
			},
			{
				Description:    "第二项：委派给「现场执导」。粗剪总成片 420 秒，冗余片段 90 秒须剪掉；调用 cut_runtime 得到 remaining_seconds，并用一两句中文报告精剪后还剩多少秒（应为 330）。",
				ExpectedOutput: "中文说明 remaining_seconds（应为 330）。",
				Agent:          fieldDirector,
			},
		},
		Process: crew.Hierarchical,
		Loop:    loopHierarchical(),
	}
}
