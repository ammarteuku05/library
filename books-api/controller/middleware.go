package controller

import (
	"books-api/shared"
	"books-api/shared/errors"
	"crypto/sha256"
	"crypto/subtle"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo"
)

func MustLoggedIn(encryptionKey string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			token, err := validateToken(authHeader, encryptionKey)
			pctx := shared.NewEmptyContext(c)
			if err != nil {
				return pctx.Fail(errors.ErrSession)
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return pctx.Fail(errors.ErrSession)
			}
			userID := string(claims["id"].(string))
			role := string(claims["role"].(string))

			c.Set("currentUser", userID)
			c.Set("role", role)
			return next(c)
		}
	}
}
func AdminMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			pctx := shared.NewEmptyContext(c)
			role := c.Get("role").(string)
			if role != "admin" {
				return pctx.Fail(errors.ErrSession)
			}

			return next(c)
		}
	}
}

func validateToken(encodedToken, key string) (*jwt.Token, error) {
	encodedToken = strings.TrimPrefix(encodedToken, "Bearer ")

	token, err := jwt.Parse(encodedToken, func(encodedToken *jwt.Token) (interface{}, error) {
		_, ok := encodedToken.Method.(*jwt.SigningMethodHMAC)

		if !ok {
			return nil, errors.ErrSessionHeader
		}

		return []byte(key), nil
	})

	if err != nil {
		return token, err
	}

	return token, nil
}

// AuthInternal
func AuthInternal(usernameExpected string, passwordExpected string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {

			usernameGot, passwordGot, ok := c.Request().BasicAuth()
			if ok {
				usernameGotHash := sha256.Sum256([]byte(usernameGot))
				passwordGotHash := sha256.Sum256([]byte(passwordGot))
				usernameExpectedHash := sha256.Sum256([]byte(usernameExpected))
				passwordExpectedHash := sha256.Sum256([]byte(passwordExpected))

				usernameMatch := (subtle.ConstantTimeCompare(usernameGotHash[:], usernameExpectedHash[:]) == 1)
				passwordMatch := (subtle.ConstantTimeCompare(passwordGotHash[:], passwordExpectedHash[:]) == 1)

				if usernameMatch && passwordMatch {
					return next(c)
				}
			}

			// else return unauthorized
			return errors.ErrSession

		}
	}
}
