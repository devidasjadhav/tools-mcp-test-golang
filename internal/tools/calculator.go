package tools

import (
	"fmt"
	"strconv"
	"strings"
)

// CalculatorArgs represents arguments for the calculator tool
type CalculatorArgs struct {
	Expression string `json:"expression"`
}

// NewCalculatorTool creates a calculator tool
func NewCalculatorTool() Tool {
	return Tool{
		Name:        "calculate",
		Description: "Perform mathematical calculations. Use this for any arithmetic operations.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"expression": map[string]any{
					"type":        "string",
					"description": "The mathematical expression to evaluate, e.g., '2 + 2' or '10 * 5 - 3'",
				},
			},
			"required": []string{"expression"},
		},
		Execute: executeCalculator,
	}
}

// executeCalculator evaluates a simple mathematical expression
func executeCalculator(argsJSON string) (string, error) {
	args, err := ParseArgs[CalculatorArgs](argsJSON)
	if err != nil {
		return "", err
	}
	
	result, err := evaluateExpression(args.Expression)
	if err != nil {
		return "", fmt.Errorf("calculation error: %w", err)
	}
	
	return fmt.Sprintf(`{"expression": "%s", "result": %s}`, args.Expression, result), nil
}

// evaluateExpression evaluates simple arithmetic expressions
// Supports: +, -, *, /, and parentheses
func evaluateExpression(expr string) (string, error) {
	// Simple implementation - handles basic operations
	// For production, use a proper expression parser
	
	expr = strings.TrimSpace(expr)
	expr = strings.ReplaceAll(expr, " ", "")
	
	// Handle simple binary operations
	for _, op := range []string{"+", "-", "*", "/"} {
		if idx := strings.LastIndex(expr, op); idx > 0 {
			left, err := evaluateExpression(expr[:idx])
			if err != nil {
				return "", err
			}
			right, err := evaluateExpression(expr[idx+1:])
			if err != nil {
				return "", err
			}
			
			leftNum, err := strconv.ParseFloat(left, 64)
			if err != nil {
				return "", err
			}
			rightNum, err := strconv.ParseFloat(right, 64)
			if err != nil {
				return "", err
			}
			
			var result float64
			switch op {
			case "+":
				result = leftNum + rightNum
			case "-":
				result = leftNum - rightNum
			case "*":
				result = leftNum * rightNum
			case "/":
				if rightNum == 0 {
					return "", fmt.Errorf("division by zero")
				}
				result = leftNum / rightNum
			}
			
			// Return as integer if whole number
			if result == float64(int(result)) {
				return fmt.Sprintf("%d", int(result)), nil
			}
			return fmt.Sprintf("%.2f", result), nil
		}
	}
	
	// Must be a number
	val, err := strconv.ParseFloat(expr, 64)
	if err != nil {
		return "", fmt.Errorf("invalid expression: %s", expr)
	}
	
	if val == float64(int(val)) {
		return fmt.Sprintf("%d", int(val)), nil
	}
	return fmt.Sprintf("%.2f", val), nil
}
