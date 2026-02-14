package tools

import (
	"fmt"
)

// ContactsArgs represents arguments for the contacts tool
type ContactsArgs struct {
	Name string `json:"name"`
}

// Contact represents a contact entry
type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Role  string `json:"role"`
}

// NewContactsTool creates a mock contacts lookup tool
func NewContactsTool() Tool {
	return Tool{
		Name:        "get_contact",
		Description: "Look up contact information for a person by name. Use this when users ask for someone's contact details.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{
					"type":        "string",
					"description": "The name of the person to look up",
				},
			},
			"required": []string{"name"},
		},
		Execute: executeContacts,
	}
}

// executeContacts looks up contact information
func executeContacts(argsJSON string) (string, error) {
	args, err := ParseArgs[ContactsArgs](argsJSON)
	if err != nil {
		return "", err
	}
	
	contact, found := lookupContact(args.Name)
	if !found {
		return fmt.Sprintf(`{"error": "Contact not found", "name": "%s"}`, args.Name), nil
	}
	
	return fmt.Sprintf(
		`{"name": "%s", "email": "%s", "phone": "%s", "role": "%s"}`,
		contact.Name, contact.Email, contact.Phone, contact.Role,
	), nil
}

// lookupContact simulates a contact database lookup
func lookupContact(name string) (Contact, bool) {
	// Mock contact database
	contacts := map[string]Contact{
		"alice":   {Name: "Alice Johnson", Email: "alice@example.com", Phone: "+1-555-0101", Role: "Engineering Manager"},
		"bob":     {Name: "Bob Smith", Email: "bob@example.com", Phone: "+1-555-0102", Role: "Senior Developer"},
		"charlie": {Name: "Charlie Brown", Email: "charlie@example.com", Phone: "+1-555-0103", Role: "Product Manager"},
		"diana":   {Name: "Diana Prince", Email: "diana@example.com", Phone: "+1-555-0104", Role: "UX Designer"},
		"eve":     {Name: "Eve Wilson", Email: "eve@example.com", Phone: "+1-555-0105", Role: "Data Scientist"},
		"frank":   {Name: "Frank Miller", Email: "frank@example.com", Phone: "+1-555-0106", Role: "DevOps Engineer"},
		"grace":   {Name: "Grace Lee", Email: "grace@example.com", Phone: "+1-555-0107", Role: "QA Lead"},
		"henry":   {Name: "Henry Chen", Email: "henry@example.com", Phone: "+1-555-0108", Role: "CTO"},
	}
	
	// Case-insensitive lookup
	lowerName := name
	if len(name) > 0 {
		lowerName = name
		if name[0] >= 'A' && name[0] <= 'Z' {
			lowerName = string(name[0]+32) + name[1:]
		}
	}
	
	contact, found := contacts[lowerName]
	return contact, found
}
