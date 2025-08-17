package app

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/schema"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// Constants for use in database validation
type AllowedDatabase string

const (
	KeggDB   = AllowedDatabase("kegg")
	EntrezDB = AllowedDatabase("entrez")
)

type WebAppRoute struct {
	route   string
	handler http.Handler
}

func NewRoute(route string, handler http.Handler) WebAppRoute {
	// TODO: add some middleware. it looks like it may be useful as I
	// add some boilerplate middleware to every route
	return WebAppRoute{route: route, handler: handler}
}

// define the custom route structs
func CreateRoutes(router *mux.Router, ctx context.Context, driver neo4j.DriverWithContext) *mux.Router {

	router.HandleFunc("/health-check", http.HandlerFunc(HealthCheckHandler))

	router.HandleFunc(
		"/api/data",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { DataQueryHandler(w, r, ctx, driver) }),
	)

	return router
}

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func DataQueryHandler(w http.ResponseWriter, r *http.Request, ctx context.Context, driver neo4j.DriverWithContext) {
	// decode the request
	dataRequest := &GetReactionNetworkRequest{}
	err := schema.NewDecoder().Decode(dataRequest, r.URL.Query())

	// return if we done goofed in the request
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("encountered an error while parsing the request: " + err.Error()))
	}

	// query the database for reactions
	reaction, err := FindReaction(ctx, driver, dataRequest)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Something went wrong while fetching reaction data. Error message: " + err.Error()))
	}

	// write the response
	response := GetReactionNetworkResponse{Reaction: reaction}
	responseString, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Something went wrong with the response from the DB..."))
	}
	w.Write(responseString)
}

func FindReaction(ctx context.Context, driver neo4j.DriverWithContext, req *GetReactionNetworkRequest) (Reaction, error) {
  query := "MATCH (r:Reaction {id: $rxn_id}) -[:Reacts]-> (p:Metabolite) RETURN p.id as id, p.smiles_string as smiles_string"
	substrateRecords, err := neo4j.ExecuteQuery(
		ctx,
		driver,
		query,
		map[string]any{"rxn_id": req.ReactionID},
		neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase("neo4j"),
	)
	if err != nil {
		return Reaction{}, err
	}

	substrates, err := constructMetabolites(substrateRecords)
	if err != nil {
		return Reaction{}, err
	}

  query = "MATCH (s:Metabolite) -[:Reacts]-> (r:Reaction {id: $rxn_id}) RETURN s.id as id, s.smiles_string as smiles_string"
	productRecords, err := neo4j.ExecuteQuery(
		ctx,
		driver,
		query,
		map[string]any{"rxn_id": req.ReactionID},
		neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase("neo4j"),
	)
	if err != nil {
		return Reaction{}, err
	}

	products, err := constructMetabolites(productRecords)
	if err != nil {
		return Reaction{}, err
	}

  query = "MATCH (r:Reaction {id: $rxn_id}) <-[:Catalyzes]- (e:Enzyme) RETURN e.id as id, e.name as name"
	enzymeRecords, err := neo4j.ExecuteQuery(
		ctx,
		driver,
		query,
		map[string]any{"rxn_id": req.ReactionID},
		neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase("neo4j"),
	)
	if err != nil {
		return Reaction{}, err
	}

	if len(enzymeRecords.Records) == 0 {
		// TODO: prob should just handle bad requests
		panic("OH NO ENZYMES")
	}
	enzymes := make([]Enzyme, len(enzymeRecords.Records))
	for index, record := range enzymeRecords.Records {
		id, exists := record.Get("id")
		if !exists {
			panic("No id exists in a node, we done goofed")
		}
		name, exists := record.Get("name")
		if !exists {
			panic("No name exists in enzyme node, we done goofed")
		}
		enzymes[index] = Enzyme{ID: id.(string), Name: name.(string)}
	}
	return Reaction{
		Substrates: substrates,
		Products:   products,
		Enzymes:    enzymes,
		ID:         req.ReactionID,
	}, nil

}

func constructMetabolites(result *neo4j.EagerResult) ([]Metabolite, error) {
	if len(result.Records) == 0 {
		// TODO: prob should just handle bad requests
		panic("OH NO RXN METABOLITES")
	}
	metabolites := make([]Metabolite, len(result.Records))
	for index, record := range result.Records {
    log.Printf("record: %s", record)
		id, exists := record.Get("id")
		if !exists {
			panic("No id exists in a node, we done goofed")
		}
		smilesString, exists := record.Get("smiles_string")
		if !exists {
			panic("No smiles exists in a node, we done goofed")
		}
		metabolites[index] = Metabolite{ID: id.(string), SmilesString: smilesString.(string)}
	}
	return metabolites, nil

}
