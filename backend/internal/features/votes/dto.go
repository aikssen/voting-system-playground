package votes

type VoteResponse struct {
	FeatureRequestID string `json:"feature_request_id"`
	VoteCount        int    `json:"vote_count"`
	HasVoted         bool   `json:"has_voted"`
}
