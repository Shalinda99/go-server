package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Expected top-level directories according to standardized structure
var expectedTopLevelDirs = []string{
	"api",
	"cmd",
	"config",
	"internal",
	"pkg",
	"scripts",
	"test",
	"third_party",
}

// Expected internal directories according to standardized structure
var expectedInternalDirs = []string{
	"app",
	"domain",
	"server",
	"repository",
}

// Expected domain subdirectories
var expectedDomainDirs = []string{
	"entity",
	"repository",
	"service",
}

// Expected server subdirectories
var expectedServerDirs = []string{
	"grpc",
	"http",
}

// Expected grpc subdirectories
var expectedGrpcDirs = []string{
	"handler",
	"middleware",
}

// Unexpected top-level directories
var unexpectedTopLevelDirs = []string{
	"domain",
	"infrastructure",
}

// ValidationIssue represents a structural issue found during validation
type ValidationIssue struct {
	Path        string
	Description string
	Severity    string // "error", "warning"
}

func main() {
	issues := validateStructure()
	
	if len(issues) == 0 {
		fmt.Println("✅ Project structure validation passed. No issues found.")
		return
	}
	
	fmt.Printf("❌ Found %d issues with project structure:\n\n", len(issues))
	
	errorCount := 0
	warningCount := 0
	
	for i, issue := range issues {
		if issue.Severity == "error" {
			errorCount++
		} else {
			warningCount++
		}
		
		fmt.Printf("%d. [%s] %s: %s\n", i+1, strings.ToUpper(issue.Severity), issue.Path, issue.Description)
	}
	
	fmt.Printf("\nSummary: %d errors, %d warnings\n", errorCount, warningCount)
	
	if errorCount > 0 {
		os.Exit(1)
	}
}

func validateStructure() []ValidationIssue {
	var issues []ValidationIssue
	
	// Check project root
	rootDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		os.Exit(1)
	}
	
	// If we're in the scripts directory, go up one level to the project root
	if filepath.Base(rootDir) == "scripts" {
		rootDir = filepath.Dir(rootDir)
	}
	
	// Validate top-level directories
	issues = append(issues, validateTopLevelDirs(rootDir)...)
	
	// Validate internal directory structure
	internalPath := filepath.Join(rootDir, "internal")
	if dirExists(internalPath) {
		issues = append(issues, validateInternalDirs(internalPath)...)
	} else {
		issues = append(issues, ValidationIssue{
			Path:        "internal",
			Description: "Required directory 'internal' is missing",
			Severity:    "error",
		})
	}
	
	// Check for unexpected top-level directories
	for _, dir := range unexpectedTopLevelDirs {
		path := filepath.Join(rootDir, dir)
		if dirExists(path) {
			issues = append(issues, ValidationIssue{
				Path:        dir,
				Description: fmt.Sprintf("Unexpected top-level directory '%s' should be moved to 'internal'", dir),
				Severity:    "error",
			})
		}
	}
	
	return issues
}

func validateTopLevelDirs(rootDir string) []ValidationIssue {
	var issues []ValidationIssue
	
	for _, dir := range expectedTopLevelDirs {
		path := filepath.Join(rootDir, dir)
		if !dirExists(path) {
			severity := "error"
			if dir == "third_party" || dir == "scripts" {
				severity = "warning" // These are optional
			}
			
			issues = append(issues, ValidationIssue{
				Path:        dir,
				Description: fmt.Sprintf("Expected directory '%s' is missing", dir),
				Severity:    severity,
			})
		}
	}
	
	return issues
}

func validateInternalDirs(internalPath string) []ValidationIssue {
	var issues []ValidationIssue
	
	// Check for expected internal directories
	for _, dir := range expectedInternalDirs {
		path := filepath.Join(internalPath, dir)
		if !dirExists(path) {
			issues = append(issues, ValidationIssue{
				Path:        filepath.Join("internal", dir),
				Description: fmt.Sprintf("Expected directory '%s' is missing", dir),
				Severity:    "error",
			})
		}
	}
	
	// Check domain directory structure
	domainPath := filepath.Join(internalPath, "domain")
	if dirExists(domainPath) {
		for _, dir := range expectedDomainDirs {
			path := filepath.Join(domainPath, dir)
			if !dirExists(path) {
				issues = append(issues, ValidationIssue{
					Path:        filepath.Join("internal", "domain", dir),
					Description: fmt.Sprintf("Expected directory '%s' is missing", dir),
					Severity:    "error",
				})
			}
		}
	}
	
	// Check server directory structure
	serverPath := filepath.Join(internalPath, "server")
	if dirExists(serverPath) {
		for _, dir := range expectedServerDirs {
			path := filepath.Join(serverPath, dir)
			if !dirExists(path) {
				severity := "error"
				if dir == "http" {
					severity = "warning" // HTTP server is optional
				}
				
				issues = append(issues, ValidationIssue{
					Path:        filepath.Join("internal", "server", dir),
					Description: fmt.Sprintf("Expected directory '%s' is missing", dir),
					Severity:    severity,
				})
			}
		}
		
		// Check grpc directory structure
		grpcPath := filepath.Join(serverPath, "grpc")
		if dirExists(grpcPath) {
			for _, dir := range expectedGrpcDirs {
				path := filepath.Join(grpcPath, dir)
				if !dirExists(path) {
					issues = append(issues, ValidationIssue{
						Path:        filepath.Join("internal", "server", "grpc", dir),
						Description: fmt.Sprintf("Expected directory '%s' is missing", dir),
						Severity:    "error",
					})
				}
			}
		}
	}
	
	// Check for unexpected directories
	entries, err := os.ReadDir(internalPath)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				dirName := entry.Name()
				if dirName == "controller" || dirName == "service" {
					issues = append(issues, ValidationIssue{
						Path:        filepath.Join("internal", dirName),
						Description: fmt.Sprintf("Unexpected directory '%s' in internal", dirName),
						Severity:    "warning",
					})
				}
			}
		}
	}
	
	return issues
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return err == nil && info.IsDir()
}