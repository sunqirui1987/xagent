package crew

import (
	"context"
	"strings"

	"github.com/sunqirui1987/xagent/pkg/knowledge"
)

func formatKnowledgeSection(chunks []knowledge.Chunk) string {
	if len(chunks) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Knowledge context (retrieved):\n")
	for i, ch := range chunks {
		if i > 0 {
			b.WriteString("\n---\n")
		}
		if ch.Source != "" {
			b.WriteString("[")
			b.WriteString(ch.Source)
			b.WriteString("]\n")
		}
		b.WriteString(ch.Content)
	}
	return b.String()
}

func (c *Crew) knowledgeRetrieveLimit() int {
	if c == nil || c.KnowledgeRetrieveLimit <= 0 {
		return 8
	}
	return c.KnowledgeRetrieveLimit
}

// knowledgeSectionForQuery runs retrieval when Crew.Knowledge is set.
func (c *Crew) knowledgeSectionForQuery(ctx context.Context, query string) (string, error) {
	if c == nil || c.Knowledge == nil {
		return "", nil
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return "", nil
	}
	chunks, err := c.Knowledge.Retrieve(ctx, q, c.knowledgeRetrieveLimit())
	if err != nil {
		return "", err
	}
	return formatKnowledgeSection(chunks), nil
}

func (c *Crew) knowledgeSectionForTask(ctx context.Context, task *Task) (string, error) {
	if task == nil {
		return "", nil
	}
	var b strings.Builder
	b.WriteString(task.Description)
	if task.ExpectedOutput != "" {
		b.WriteString("\n")
		b.WriteString(task.ExpectedOutput)
	}
	return c.knowledgeSectionForQuery(ctx, b.String())
}

func (c *Crew) userMessageForTask(ctx context.Context, task *Task, prior string) (string, error) {
	user := buildUserMessage(task, prior)
	if c == nil || c.Knowledge == nil {
		return user, nil
	}
	ksec, err := c.knowledgeSectionForTask(ctx, task)
	if err != nil {
		return "", err
	}
	if ksec != "" {
		user = ksec + "\n\n" + user
	}
	return user, nil
}
