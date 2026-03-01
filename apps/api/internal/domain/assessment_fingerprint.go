package domain

import "strings"

func AssessmentQuestionFingerprint(q AssessmentQuestion) string {
	var builder strings.Builder
	builder.WriteString(strings.TrimSpace(q.Prompt))
	builder.WriteString("|")
	builder.WriteString(strings.TrimSpace(q.CorrectOptionID))
	for _, op := range q.Options {
		builder.WriteString("|")
		builder.WriteString(strings.TrimSpace(op.ID))
		builder.WriteString(":")
		builder.WriteString(strings.TrimSpace(op.Text))
	}
	return builder.String()
}
