package app

type GetReactionNetworkRequest struct {
	ReactionID string `schema:"rxn_id"`
}

type GetReactionNetworkResponse struct {
	Reaction Reaction `json:"rxn"`
}

// Nested structures that support the main get/post requests/responses
type Reaction struct {
	Substrates []Metabolite `json:"substrates"`
	Products   []Metabolite `json:"products"`
	ID         string       `json:"rxn_id"`
	Enzymes    []Enzyme     `json:"enzymes"`
}

type Metabolite struct {
	ID           string `json:"metabolite_id"`
	SmilesString string `json:"smiles"`
}

type Enzyme struct {
	ID       string `json:"enzyme_id"`
	Name     string `json:"name"`
	Sequence string `json:"sequence"`
}
