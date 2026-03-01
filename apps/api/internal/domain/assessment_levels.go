package domain

import "strings"

var assessmentLevelOrder = []string{
	"新人·一阶", "新人·二阶", "新人·三阶", "新人·四阶",
	"进阶·一阶", "进阶·二阶", "进阶·三阶", "进阶·四阶",
	"高级·一阶", "高级·二阶", "高级·三阶", "高级·四阶",
	"顶尖·一阶", "顶尖·二阶", "顶尖·三阶", "顶尖·四阶",
}

var assessmentLevelAlias = map[string]string{
	"entry":        "新人·一阶",
	"foundation":   "新人·一阶",
	"intermediate": "进阶·一阶",
	"advanced":     "高级·一阶",
	"新人":           "新人·一阶",
	"进阶":           "进阶·一阶",
	"高级":           "高级·一阶",
	"顶尖":           "顶尖·一阶",
}

func AssessmentLevelOptions() []string {
	items := make([]string, len(assessmentLevelOrder))
	copy(items, assessmentLevelOrder)
	return items
}

func NormalizeAssessmentLevelLabel(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if mapped, ok := assessmentLevelAlias[strings.ToLower(trimmed)]; ok {
		return mapped
	}
	for _, level := range assessmentLevelOrder {
		if level == trimmed {
			return level
		}
	}
	return ""
}

func NormalizeAssessmentTargetLevel(value string) string {
	return NormalizeAssessmentLevelLabel(value)
}

func IsValidAssessmentLevelLabel(value string) bool {
	return NormalizeAssessmentLevelLabel(value) != ""
}

func AssessmentDifficultyBand(value string) string {
	normalized := strings.TrimSpace(strings.ToLower(value))
	switch normalized {
	case "foundation", "intermediate", "advanced":
		return normalized
	}

	level := NormalizeAssessmentLevelLabel(value)
	switch {
	case strings.HasPrefix(level, "新人"):
		return "foundation"
	case strings.HasPrefix(level, "进阶"):
		return "intermediate"
	case strings.HasPrefix(level, "高级"), strings.HasPrefix(level, "顶尖"):
		return "advanced"
	default:
		return ""
	}
}

func DefaultAssessmentLevelForBand(band string) string {
	switch strings.TrimSpace(strings.ToLower(band)) {
	case "foundation":
		return "新人·一阶"
	case "advanced":
		return "高级·一阶"
	default:
		return "进阶·一阶"
	}
}

func AssessmentLevelsForBand(band string) []string {
	switch strings.TrimSpace(strings.ToLower(band)) {
	case "foundation":
		return []string{"新人·一阶", "新人·二阶", "新人·三阶", "新人·四阶"}
	case "advanced":
		return []string{"高级·一阶", "高级·二阶", "高级·三阶", "高级·四阶", "顶尖·一阶", "顶尖·二阶", "顶尖·三阶", "顶尖·四阶"}
	default:
		return []string{"进阶·一阶", "进阶·二阶", "进阶·三阶", "进阶·四阶"}
	}
}

func AssessmentLevelRank(level string) int {
	normalized := NormalizeAssessmentLevelLabel(level)
	for idx, item := range assessmentLevelOrder {
		if item == normalized {
			return idx
		}
	}
	return -1
}
