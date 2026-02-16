package repository

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"time"

	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bwmarrin/snowflake"
	"github.com/golang-jwt/jwt/v5"
	"github.com/oklog/ulid/v2"
)

type UserClaim struct {
	jwt.RegisteredClaims
	Email     string   `json:"email"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Scopes    []string `json:"scopes"`
	UUID      string   `json:"uuid"`
	Groups    []string `json:"groups"`
	UserID    int      `json:"user_id"`
}

func (repo *BlueAdminRepository) PasswordsMatch(hashedPassword, currPassword string) bool {

	//  var currPasswordHash = models.HashFunc(currPassword, repo.Cfg)
	// 	return hashedPassword == currPasswordHash
	return models.PasswordsMatch(hashedPassword, currPassword)
}

// source of this token encode decode functions
// https://github.com/gurleensethi/go-jwt-tutorial/blob/main/main.go
func (repo *BlueAdminRepository) CreateJWTToken(user models.User, scopes, groups []string, duration int) (string, error) {
	my_claim := UserClaim{
		RegisteredClaims: jwt.RegisteredClaims{},
		Email:            user.Email,
		FirstName:        user.FirstName,
		LastName:         user.LastName,
		Scopes:           scopes,
		UUID:             user.UUID,
		Groups:           groups,
		UserID:           int(user.ID),
	}

	salt_a, _ := repo.GetJwtSalt()
	exp := time.Now().UTC().Add(time.Duration(duration) * time.Minute)
	my_claim.ExpiresAt = jwt.NewNumericDate(exp)
	my_claim.Issuer = "Blue Admin"
	my_claim.Subject = "UI Authentication Token"
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, my_claim)
	signedString, err := token.SignedString([]byte(salt_a))
	if err != nil {
		return "", fmt.Errorf("error creating signed string: %v", err)
	}

	return signedString, nil
}

func (repo *BlueAdminRepository) ParseJWTToken(jwtToken string) (UserClaim, error) {
	salt_a, salt_b := repo.GetJwtSalt()
	response_a := UserClaim{}
	response_b := UserClaim{}

	token_a, aerr := jwt.ParseWithClaims(jwtToken, &response_a, func(token *jwt.Token) (any, error) {
		return []byte(salt_a), nil
	})
	token_b, berr := jwt.ParseWithClaims(jwtToken, &response_b, func(token *jwt.Token) (any, error) {
		return []byte(salt_b), nil
	})

	if aerr != nil && berr != nil {
		return UserClaim{}, aerr
	}

	// check token validity, for example token might have been expired
	if !token_a.Valid {
		if !token_b.Valid {
			return UserClaim{}, fmt.Errorf("invalid token with second salt")
		}
		return response_b, nil
	}
	return response_a, nil

}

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

// func uintPtr(u uint) *uint { return &u }

// func float64Ptr(f float64) *float64 { return &f }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Now() // Fallback to current time if parsing fails
	}
	return t
}
