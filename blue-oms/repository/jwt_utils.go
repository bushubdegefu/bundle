package repository

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/oklog/ulid/v2"
)

// Return Unique values in list
func UniqueSlice(slice []string) []string {
	keys := make(map[string]bool)
	list := []string{}
	for _, entry := range slice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}

// Return Unique values in list
func CheckValueExistsInSlice(slice []string, role_test string) bool {
	for _, role := range slice {
		if role == role_test || role == "superuser" {
			return true
		}
	}
	return false
}

// Struct to Map conversion function
func StructToMap(input any) (map[string]any, error) {
	// Create an empty map
	result := make(map[string]any)

	// Get the reflect value of the struct
	val := reflect.ValueOf(input)

	// Ensure that the input is a pointer to a struct
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// Check if the input is a struct
	if val.Kind() != reflect.Struct {
		return nil, fmt.Errorf("input is not a struct")
	}

	// Loop through the struct fields
	for i := 0; i < val.NumField(); i++ {
		// Get the field and its name
		field := val.Field(i)
		fieldName := val.Type().Field(i).Name

		// Insert the field name and value into the map
		result[fieldName] = field.Interface()
	}

	return result, nil
}

func GenerateULID10() string {
	t := time.Now().UTC()
	entropy := ulid.Monotonic(rand.New(rand.NewSource(t.UnixNano())), 0)

	full := ulid.MustNew(ulid.Timestamp(t), entropy).String()
	short := full[:10] // first 10 chars

	return strings.ToUpper(short)
}

// generateSnowflake10 generates a Snowflake-based ID like "ATT-XXXXXXXXXX"
func GenerateSnowflake10(node *snowflake.Node) string {
	id := node.Generate().Base32() // Base32 encoding, uppercase
	if len(id) > 10 {
		id = id[:10] // truncate to 10 chars
	}
	return id
}

func sPtr(s string) *string { return &s }

func boolPtr(b bool) *bool { return &b }

func timePtr(b time.Time) *time.Time {
	return &b
}

func uintPtr(u uint) *uint       { return &u }
func uint64Ptr(u uint64) *uint64 { return &u }
func int64Ptr(u int64) *int64    { return &u }
func intPtr(u int) *int          { return &u }

func float64Ptr(f float64) *float64 { return &f }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Now() // Fallback to current time if parsing fails
	}
	return t
}
