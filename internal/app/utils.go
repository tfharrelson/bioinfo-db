package app

import (
	"strings"
)

func FromSMILES(smiles string) Molecule {
	atoms := []Atom{}
	bonds := []Bond{}
	var prevAtom *Atom
	var prevBond *Bond
	atomIndex := 0
	runes := []rune(smiles)
	for index, smilesChar := range runes {
		if smilesChar == '(' {
			if prevAtom == nil {
				panic("Cannot create a branch of no previous atom exists")
			}
			lastParenIndex := strings.LastIndex(smiles, ")")
			index = index + lastParenIndex + 1
			branchMolecule := FromSMILES(smiles[index : lastParenIndex+1])
			atoms = append(atoms, branchMolecule.Atoms...)
			bonds = append(bonds, Bond{FirstIndex: atomIndex, SecondIndex: atomIndex + 1, Order: Single})
			atomIndex = atomIndex + len(branchMolecule.Atoms)
		} else if strings.ContainsRune("BCNOPSFI", smilesChar) {
			// TODO: figure out how to handle Cl and Br elements (additionally any two character elements)
			// runes may not work for this...
			if prevBond == nil {
				bonds = append(bonds, Bond{FirstIndex: atomIndex, SecondIndex: atomIndex + 1, Order: Single})
			} else {
				bonds = append(bonds, *prevBond)
				prevBond = nil
			}
			atoms = append(atoms, Atom{Symbol: string(smilesChar), Chirality: R})
			atomIndex = atomIndex + 1
		} else if smilesChar == '=' {
			prevBond = &Bond{FirstIndex: atomIndex, SecondIndex: atomIndex + 1, Order: Double}
		} else if smilesChar == '#' {
			prevBond = &Bond{FirstIndex: atomIndex, SecondIndex: atomIndex + 1, Order: Triple}
		} else {
			panic("Unknown smiles character, " + string(smilesChar) + ", encountered!")
		}
	}
	// TODO: molecule ID should not be hardcoded here
	// The database specific schema should be separated from this domain model
	// e.g. the ID should get set by the database insert instead of dictated here
	// refactor this so that ID is not on this domain model
	return Molecule{ID: "1", Name: "", Atoms: atoms, Bonds: bonds}
}
