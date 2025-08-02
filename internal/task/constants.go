package task

const (
	// Badge-related tasks (existing)
	UpdateAllBadgesTask            = "user:badge:update_badges_task"
	UpdateUserBadgeScoresTask      = "user:badge:update_scores_task"
	UpdateSingleUserBadgeScoreTask = "user:badge:update_single_score_task"

	// Email processing tasks (new)
	EmailProcessingTask = "email:processing:forward_mail"
)
