package model

type ReRankEnum string

var (
	LLM_RERANK           ReRankEnum = "LLM_RERANK"
	CROSS_ENCODER_RERANK ReRankEnum = "CROSS_ENCODER_RERANK"
	NONE_RERANK          ReRankEnum = "NONE_RERANK"
)

func MatchReRankEnum(enumValue string) ReRankEnum {
	switch enumValue {
	case "LLM_RERANK":
		return LLM_RERANK
	case "CROSS_ENCODER_RERANK":
		return CROSS_ENCODER_RERANK
	case "NONE_RERANK":
		return "NONE_RERANK"
	default:
		return "NONE_RERANK"
	}
}
