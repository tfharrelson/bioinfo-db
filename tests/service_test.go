package tests

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/tfharrelson/bioinfo-db/internal/app"
  "github.com/tfharrelson/bioinfo-db/cmd"
)

var a app.App

func TestMain(m *testing.M) {
	a.Initialize()
	code := m.Run()
	os.Exit(code)
}

func getTestReaction() app.Reaction {
	// define the substrates
	pyr := app.Metabolite{ID: "C00032", SmilesString: "CC(=O)C(=O)[O-]"}
	thi := app.Metabolite{ID: "C00068", SmilesString: "CC1=C(SC=[N+]1CC2=CN=C(N=C2N)C)CCOP(=O)(O)OP(=O)(O)O"}

	// define the products
	hoetThia := app.Metabolite{ID: "C05125", SmilesString: "CC1=C(SC(=[N+]1CC2=CN=C(N=C2N)C)C(C)O)CCOP(=O)(O)OP(=O)(O)O"}
	co2 := app.Metabolite{ID: "C00011", SmilesString: "C(=O)=O"}

	// define the enzymes
	pyrDehy := app.Enzyme{ID: "1.2.4.1", Name: "pyruvate dehydrogenase"}
	aceSynth := app.Enzyme{ID: "2.2.1.6", Name: "acetolactate synthase"}
	pyrDecarb := app.Enzyme{ID: "4.1.1.1", Name: "pyruvate decarboxylase"}

	return app.Reaction{
		Substrates: []app.Metabolite{pyr, thi},
		Products:   []app.Metabolite{hoetThia, co2},
		ID:         "R00014",
		Enzymes:    []app.Enzyme{pyrDehy, aceSynth, pyrDecarb},
	}
}

func setupTestDb() {
  cmd.InitializeDevDb() 
}

func getTestDriver() neo4j.DriverWithContext {
  dbUri := "neo4j://localhost:7687"
  dbUser := "neo4j"
  dbPass := "password"
	driver, err := neo4j.NewDriverWithContext(dbUri, neo4j.BasicAuth(dbUser, dbPass, ""))
	if err != nil {
		panic("uh oh")
	}
	return driver
}

func TestFindReactions(t *testing.T) {
  fmt.Println("testing find reactions")
	getRequest := app.GetReactionNetworkRequest{
		ReactionID: "R00014",
	}
  // setupTestDb()
	ctx := context.Background()
	driver := getTestDriver()
  fmt.Println("got driver")
	defer driver.Close(ctx)

	// load up a reaction
	testReaction := getTestReaction()
  fmt.Println("got test reaction")
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
  fmt.Println("got session")
  _, err := session.ExecuteWrite(ctx,
		func(tx neo4j.ManagedTransaction) (any, error) {
			// create the reaction node
			tx.Run(
				ctx, `
        CREATE (r:Reaction {id: $rxnId})
        CREATE (s:Metabolite {id: $subId, smiles_string: $sub_smiles_string})
        CREATE (s)-[:Reacts]->(r)
        CREATE (p:Metabolite {id: $prodId, smiles_string: $prod_smiles_string})
        CREATE (r)-[:Reacts]->(p)
        CREATE (e:Enzyme {id: $enzId, name: $enzName, sequence: $enzSequence})
        CREATE (e)-[:Catalyzes]->(r)
        `,
				map[string]any{
					"rxnId": testReaction.ID,
          "subId": testReaction.Substrates[0].ID,
          "sub_smiles_string": testReaction.Substrates[0].SmilesString,
          "prodId": testReaction.Products[0].ID,
          "prod_smiles_string": testReaction.Products[0].SmilesString,
          "enzId": testReaction.Enzymes[0].ID,
          "enzName": testReaction.Enzymes[0].Name,
          "enzSequence": testReaction.Enzymes[0].Sequence,
				},
			)

			// // create the substrate nodes
			// for _, substrate := range testReaction.Substrates {
			// 	_, err := tx.Run(
			// 		ctx, `
			//        CREATE (Metabolite {id: $id, smiles_string: $smiles_string})
			//        `,
			// 		map[string]any{
			// 			"id":            substrate.ID,
			// 			"smiles_string": substrate.SmilesString,
			// 		},
			// 	)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			//
			// 	// add the link to the reaction
			// 	_, err = tx.Run(
			// 		ctx, `
			//        MATCH (r:Reaction {id: $rxnId})
			//        MATCH (s:Metabolite {id: $subId})
			//        CREATE (s)-[:Reacts]->(r)
			//        `,
			// 		map[string]any{
			// 			"rxnId": testReaction.ID,
			// 			"subId": substrate.ID,
			// 		},
			// 	)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// }
			//
			// for _, product := range testReaction.Products {
			// 	_, err := tx.Run(
			// 		ctx, `
			//        CREATE (Metabolite {id: $id, smiles_string: $smiles_string})
			//        `,
			// 		map[string]any{
			// 			"id":            product.ID,
			// 			"smiles_string": product.SmilesString,
			// 		},
			// 	)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			//
			// 	// add the link to the reaction
			// 	_, err = tx.Run(
			// 		ctx, `
			//        MATCH (r:Reaction {id: $rxnId})
			//        MATCH (p:Metabolite {id: $subId})
			//        CREATE (r)-[:Reacts]->(p)
			//        `,
			// 		map[string]any{
			// 			"rxnId": testReaction.ID,
			// 			"subId": product.ID,
			// 		},
			// 	)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// }
			//
			// // add enzymes
			// for _, enzyme := range testReaction.Enzymes {
			// 	_, err := tx.Run(
			// 		ctx, `
			//        CREATE (Enzyme {id: $id, name: $name, sequence: $sequence})
			//        `,
			// 		map[string]any{
			// 			"id":       enzyme.ID,
			// 			"name":     enzyme.Name,
			// 			"sequence": enzyme.Sequence,
			// 		},
			// 	)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			//
			// 	// add the link to the reaction
			// 	_, err = tx.Run(
			// 		ctx, `
			//        MATCH (r:Reaction {id: $rxnId})
			//        MATCH (e:Enzyme {id: $enzymeId})
			//        CREATE (e)-[:Catalyzes]->(r)
			//        `,
			// 		map[string]any{
			// 			"rxnId":    testReaction.ID,
			// 			"enzymeId": enzyme.ID,
			// 		},
			// 	)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// }
			return testReaction.ID, nil
		},
	)
  if err != nil {
    log.Fatal(err)
  }
  fmt.Println("set up test reaction")

	rxn, err := app.FindReaction(ctx, driver, &getRequest)
	if err != nil {
		t.Fatalf(`Error encountered when finding reaction. This should not happen. Error = %q`, err)
	}
	if rxn.ID != "R00014" {
		t.Fatalf(`Unsuspected reaction found! found %q when "R00014" is desired`, rxn.ID)
	}
}

// Test that we can spin up a server without crashing
/*
func TestHealthCheck(t *testing.T) {
	request, _ := http.NewRequest(http.MethodGet, "/health-check", nil)
	response := executeRequest(request)

	// make sure we get a 200 ok
	checkResponseCode(t, http.StatusOK, response.Code)
}

func TestDataRequest(t *testing.T) {
	request, _ := http.NewRequest(http.MethodGet, "/api/data", nil)
	response := executeRequest(request)

	// make sure we get a 200 ok
	checkResponseCode(t, http.StatusOK, response.Code)

	// make sure that the response body contains what we think it should
	// first convert the json into a map
	var rxnStruct app.GetReactionNetworkResponse
	json.Unmarshal(response.Body.Bytes(), &rxnStruct)

	// now let's see if we have a list of one reaction
	rxns := rxnStruct.Reactions
	if len(rxns) != 1 {
		t.Errorf("Found too many reactions, expected 1 and found %d", len(rxns))
	}
}

func executeRequest(req *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()

	a.Router.ServeHTTP(response, req)

	return response
}

func checkResponseCode(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Errorf("Expected response code %d. Got %d\n", expected, actual)
	}
}
*/
