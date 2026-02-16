package repository

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"math/rand"
	"strconv"
	//"github.com/bushubdegefu/blue-bundle/configs"
)

const (
	charsetLen = 62
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func GenerateRandomString(length int) (string, error) {
	result := make([]byte, length)

	for i := range length {
		index := rand.Intn(charsetLen)
		result[i] = charset[index]
	}

	return string(result), nil
}

func (repo *BlueAdminRepository) JWTSaltUpdate() {
	//  getting salt length from configuration file
	salt_length, _ := strconv.Atoi(repo.Cfg.Get("JWT_SALT_LENGTH"))

	//  generating for salt A
	salt_a, _ := GenerateRandomString(salt_length)

	//  defining jwt _object to work with
	var jwt_object models.JwtSalt

	// Fethching the JWT object if it exists
	repo.DB.Model(&models.JwtSalt{}).Where("id = ?", 1).First(&jwt_object)

	// If it exists updating or creating if it does not exist
	if jwt_object.ID == 1 {
		// salt_b =
		jwt_object.SaltB = jwt_object.SaltA
		jwt_object.SaltA = salt_a

		tx := repo.DB.Begin()
		if err := repo.DB.Updates(&jwt_object).Error; err != nil {

			tx.Rollback()
		}
		tx.Commit()

		//Clear cache if updated
		// Removing Cache if update sucess
		cacheKey := "blue_admin	_salt:1"
		repo.Cache.Delete(cacheKey)

	} else {
		// generating salt b and creating new
		salt_b, _ := GenerateRandomString(salt_length)
		jwt_object.SaltA = salt_a
		jwt_object.SaltB = salt_b

		tx := repo.DB.Begin()
		// add  data using transaction if values are valid
		if err := tx.Create(&jwt_object).Error; err != nil {

			tx.Rollback()

		}
		tx.Commit()

	}

}

func (repo *BlueAdminRepository) GetJwtSalt() (salt_a string, salt_b string) {

	// checking Cache if it exists
	cacheKey := "blue_admin_salt:1"
	if cachedJwtSalt, found := repo.Cache.Get(cacheKey); found {
		return cachedJwtSalt.(*models.JwtSaltGet).SaltA, cachedJwtSalt.(*models.JwtSaltGet).SaltB
	}

	var jwt_object models.JwtSalt
	// Fethching the JWT object if it exists
	repo.DB.Model(&models.JwtSalt{}).Where("id = ?", 1).First(&jwt_object)

	// check cache

	salt_a = jwt_object.SaltA
	salt_b = jwt_object.SaltB
	if salt_a == "" {
		repo.JWTSaltUpdate()
	}

	// Setting Cache before returning the user
	repo.Cache.Set(cacheKey, &models.JwtSaltGet{SaltA: jwt_object.SaltA, SaltB: jwt_object.SaltB})

	return salt_a, salt_b

}
