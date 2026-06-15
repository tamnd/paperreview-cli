package paperreview

// ReviewResult is the response from GET /api/review/{token}.
type ReviewResult struct {
	Token   string `json:"token"   kit:"id" table:"token"`
	Status  string `json:"status"           table:"status"`
	Title   string `json:"title"            table:"title"`
	Summary string `json:"summary"          table:"summary"`
	Score   string `json:"score"            table:"score"`
}

// SubmitResult is the response from POST /api/review.
type SubmitResult struct {
	Token   string `json:"token"   kit:"id" table:"token"`
	Status  string `json:"status"           table:"status"`
	Message string `json:"message"          table:"message"`
}
