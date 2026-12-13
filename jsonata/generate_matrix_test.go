package jsonata

import (
	"os"
	"strings"
	"testing"
)

func TestCompatibilityMatrixUpToDate(t *testing.T) {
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

	currentMatrix := strings.TrimSpace(matrixDoc[startIndex:endIndex])
	expectedMatrix := strings.TrimSpace(matrix)

	// Normalize Windows line endings just in case
	currentMatrix = strings.ReplaceAll(currentMatrix, "\r\n", "\n")
	expectedMatrix = strings.ReplaceAll(expectedMatrix, "\r\n", "\n")

	if currentMatrix != expectedMatrix {
		t.Errorf("%s compatibility matrix is out of date. Please run 'UPDATE_MATRIX=1 go test ./jsonata -run TestUpdateCompatibilityMatrix' to update it.\n\nExpected:\n%s\n\nActual:\n%s", compatibilityMatrixPath, expectedMatrix, currentMatrix)
	}
}
