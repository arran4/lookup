package jsonata

import (
	"os"
	"strings"
	"testing"
)

func readMatrixSection(t *testing.T) (doc string, startIndex, endIndex int) {
	t.Helper()

	data, err := os.ReadFile(compatibilityMatrixPath)
	if err != nil {
		t.Fatalf("Failed to read %s: %v", compatibilityMatrixPath, err)
	}
	doc = string(data)

	const startToken = "| Feature Group | Passed | Failed | Unsupported |"
	startIndex = strings.Index(doc, startToken)
	if startIndex == -1 {
		t.Fatalf("Could not find start of compatibility matrix in %s", compatibilityMatrixPath)
	}

	relEnd := strings.Index(doc[startIndex:], "\n\n")
	if relEnd == -1 {
		endIndex = len(doc)
	} else {
		endIndex = startIndex + relEnd
	}
	return doc, startIndex, endIndex
}

func TestCompatibilityMatrixUpToDate(t *testing.T) {
	matrix, err := generateCompatibilityMatrix(testData)
	if err != nil {
		t.Fatalf("Failed to generate compatibility matrix: %v", err)
	}

	doc, startIndex, endIndex := readMatrixSection(t)
	currentMatrix := strings.TrimSpace(doc[startIndex:endIndex])
	expectedMatrix := strings.TrimSpace(matrix)

	// Normalize Windows line endings just in case
	currentMatrix = strings.ReplaceAll(currentMatrix, "\r\n", "\n")
	expectedMatrix = strings.ReplaceAll(expectedMatrix, "\r\n", "\n")

	if currentMatrix != expectedMatrix {
		t.Errorf("%s compatibility matrix is out of date. Please run 'UPDATE_MATRIX=1 go test ./jsonata -run TestUpdateCompatibilityMatrix' to update it.\n\nExpected:\n%s\n\nActual:\n%s", compatibilityMatrixPath, expectedMatrix, currentMatrix)
	}
}

func TestUpdateCompatibilityMatrix(t *testing.T) {
	if os.Getenv("UPDATE_MATRIX") != "1" {
		t.Skip("Set UPDATE_MATRIX=1 to update " + compatibilityMatrixPath)
	}

	matrix, err := generateCompatibilityMatrix(testData)
	if err != nil {
		t.Fatalf("Failed to generate compatibility matrix: %v", err)
	}

	doc, startIndex, endIndex := readMatrixSection(t)

	// Ensure consistent line endings
	formattedMatrix := strings.TrimSpace(matrix)
	if strings.Contains(doc, "\r\n") {
		formattedMatrix = strings.ReplaceAll(formattedMatrix, "\n", "\r\n")
	}

	newMatrixDoc := doc[:startIndex] + formattedMatrix + doc[endIndex:]
	if err := os.WriteFile(compatibilityMatrixPath, []byte(newMatrixDoc), 0644); err != nil {
		t.Fatalf("Failed to write %s: %v", compatibilityMatrixPath, err)
	}
}
