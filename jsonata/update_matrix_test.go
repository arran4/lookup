package jsonata

import (
	"os"
	"strings"
	"testing"
)

func TestUpdateCompatibilityMatrix(t *testing.T) {
	if os.Getenv("UPDATE_MATRIX") != "1" {
		t.Skip("Set UPDATE_MATRIX=1 to update " + compatibilityMatrixPath)
	}

	matrix, err := generateCompatibilityMatrix(testData)
	if err != nil {
		t.Fatalf("Failed to generate compatibility matrix: %v", err)
	}

	matrixDocData, err := os.ReadFile(compatibilityMatrixPath)
	if err != nil {
		t.Fatalf("Failed to read %s: %v", compatibilityMatrixPath, err)
	}

	matrixDoc := string(matrixDocData)

	startToken := "| Feature Group | Passed | Failed | Unsupported |"
	startIndex := strings.Index(matrixDoc, startToken)
	if startIndex == -1 {
		t.Fatalf("Could not find start of compatibility matrix in %s", compatibilityMatrixPath)
	}

	endIndex := strings.Index(matrixDoc[startIndex:], "\n\n")
	if endIndex == -1 {
		endIndex = len(matrixDoc)
	} else {
		endIndex += startIndex
	}

	// Ensure consistent line endings
	formattedMatrix := strings.TrimSpace(matrix)

	if strings.Contains(matrixDoc, "\r\n") {
		formattedMatrix = strings.ReplaceAll(formattedMatrix, "\n", "\r\n")
	}

	newMatrixDoc := matrixDoc[:startIndex] + formattedMatrix + matrixDoc[endIndex:]

	err = os.WriteFile(compatibilityMatrixPath, []byte(newMatrixDoc), 0644)
	if err != nil {
		t.Fatalf("Failed to write %s: %v", compatibilityMatrixPath, err)
	}
}
