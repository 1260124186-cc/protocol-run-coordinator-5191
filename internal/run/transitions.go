package run

import "example.com/protocol-run-coordinator/internal/model"

func CanReview(current model.RunStatus) bool {
	return current == model.RunAwaitingReview
}
