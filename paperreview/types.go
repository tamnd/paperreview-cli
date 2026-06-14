package paperreview

// ReviewResult is the response from GET /api/review/{token}.
type ReviewResult struct {
	Token   string `json:"token"`
	Status  string `json:"status"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Score   any    `json:"score"`
	Review  string `json:"review"`
}

// SubmitResult is the response from POST /api/review.
type SubmitResult struct {
	Token   string `json:"token"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
