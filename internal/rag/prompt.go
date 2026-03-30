package rag

import (
	"fmt"
	"strings"

	"missay_Go_rag/internal/model"
)

type PromptBuilder struct{}

func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{}
}

func (b *PromptBuilder) BuildAnswerPrompt(question string, refs []model.ScoredChunk) (string, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return "", fmt.Errorf("question is required")
	}

	if len(refs) == 0 {
		return fmt.Sprintf("你是一个面试问答助手。\n用户问题：%s\n当前没有可用参考资料，请直接回答“当前资料不足以回答该问题”。", question), nil
	}

	var sb strings.Builder
	sb.WriteString("你是一个面试问答助手。请严格依据给定参考资料回答问题。\n")
	sb.WriteString("如果参考资料不足，请明确回答“当前资料不足以回答该问题”，不要编造。\n\n")
	sb.WriteString("参考资料：\n")

	for i, ref := range refs {
		sb.WriteString(fmt.Sprintf(
			"[%d] 文档：%s | chunk=%d | score=%.4f\n%s\n\n",
			i+1,
			ref.Chunk.DocumentName,
			ref.Chunk.Index,
			ref.Score,
			strings.TrimSpace(ref.Chunk.Content),
		))
	}

	sb.WriteString("用户问题：\n")
	sb.WriteString(question)
	sb.WriteString("\n\n请给出准确、简洁、有条理的回答，并尽量引用参考资料中的关键信息。")

	return sb.String(), nil
}
