package utils

import (
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"

	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

// Возвращает время в типе string
func FormatTime(t time.Time) string {
	return t.Format(time.DateTime)
}

// --------------------------------------------------------------------|

// Проверка длинны сообщения
func ValidateMessage(content string) error {
	if len(content) == 0 {
		return fmt.Errorf("message is empty")
	}
	if utf8.RuneCountInString(content) > 200 {
		return fmt.Errorf("the message is too long")
	}
	return nil
}

// --------------------------------------------------------------------|

// Check post details
func ValidatePost(p models.Post) error {
	if err := isEmptyPost(p); err != nil {
		return err
	}

	if err := checkLenPost(p); err != nil {
		return err
	}
	return nil
}

// --------------------------------------------------------------------|

// Checking for emptiness
func isEmptyPost(p models.Post) error {
	if utf8.RuneCountInString(p.Title) == 0 {
		return fmt.Errorf("title is empty")
	}

	if utf8.RuneCountInString(p.Content) == 0 {
		return fmt.Errorf("content is empty")
	}

	if len(p.Categories) == 0 {
		return fmt.Errorf("at least one category must be selected")
	}
	return nil
}

// --------------------------------------------------------------------|

// Checks the length of the post data
func checkLenPost(p models.Post) error {
	if utf8.RuneCountInString(p.Title) < 5 || utf8.RuneCountInString(p.Title) > 50 {
		return fmt.Errorf("the title must contain 5-50 characters")
	}

	if utf8.RuneCountInString(p.Content) < 5 || utf8.RuneCountInString(p.Content) > 10000 {
		return fmt.Errorf("the content must contain 5-10000 characters")
	}

	if len(p.Categories) > 3 {
		return fmt.Errorf("you can only select a maximum of 3 categories")
	}
	return nil
}

// --------------------------------------------------------------------|

// Verifying user data
func ValidateUser(u models.User) error {
	if err := isEmpty(u); err != nil {
		return err
	}

	if err := checkLen(u); err != nil {
		return err
	}

	if err := isCorrectly(u); err != nil {
		return err
	}
	return nil
}

// --------------------------------------------------------------------|

// Check for empty user data
func isEmpty(u models.User) error {
	if len(u.Nickname) == 0 {
		return fmt.Errorf("nickname is empty")
	}

	if len(u.FirstName) == 0 {
		return fmt.Errorf("first name is empty")
	}

	if len(u.LastName) == 0 {
		return fmt.Errorf("last name is empty")
	}

	if len(u.Gender) == 0 {
		return fmt.Errorf("gender is empty")
	}

	if len(u.Email) == 0 {
		return fmt.Errorf("email is empty")
	}

	if len(u.Password) == 0 {
		return fmt.Errorf("password is empty")
	}
	return nil
}

// --------------------------------------------------------------------|

// Checking the length of user data
func checkLen(u models.User) error {
	if len(u.Nickname) < 4 || len(u.Nickname) > 20 {
		return fmt.Errorf("the nickname can contain from 4 to 20 characters")
	}

	if len(u.FirstName) < 4 || len(u.FirstName) > 20 {
		return fmt.Errorf("the first name can contain from 4 to 20 characters")
	}

	if len(u.LastName) < 4 || len(u.LastName) > 20 {
		return fmt.Errorf("the last name can contain from 4 to 20 characters")
	}

	if u.Age < 13 || u.Age > 90 {
		return fmt.Errorf("age can be from 13 to 90")
	}

	if len(u.Email) < 5 || len(u.Email) > 256 {
		return fmt.Errorf("the email can contain from 5 to 256 characters")
	}

	if len(u.Password) < 6 || len(u.Password) > 72 {
		return fmt.Errorf("the password can contain from 6 to 72 characters")
	}
	return nil
}

// --------------------------------------------------------------------|

// Verifying the correctness of user data
func isCorrectly(u models.User) error {
	regName := `^[a-zA-Z0-9_-]+$`
	regEmail := `^[a-z0-9._]+@[a-z0-9]+\.[a-z]{2,}$`
	regPassword := `^[a-zA-Z]+[0-9_!@#$%&^*]+$`

	if !regexp.MustCompile(regName).MatchString(u.Nickname) {
		return fmt.Errorf("wrong nickname")
	}

	if !regexp.MustCompile(regName).MatchString(u.FirstName) {
		return fmt.Errorf("wrong first name")
	}

	if !regexp.MustCompile(regName).MatchString(u.LastName) {
		return fmt.Errorf("wrong last name")
	}

	if u.Gender != "male" && u.Gender != "female" {
		return fmt.Errorf("gender can be male or female")
	}

	if !regexp.MustCompile(regEmail).MatchString(u.Email) {
		return fmt.Errorf("wrong email")
	}

	password := regexp.MustCompile(regPassword)
	hasUpper := regexp.MustCompile(`[A-Z]`)
	hasDigit := regexp.MustCompile(`[0-9]`)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*_]`)

	if !(password.MatchString(u.Password) && hasUpper.MatchString(u.Password) && hasDigit.MatchString(u.Password) && hasSpecial.MatchString(u.Password)) {
		return fmt.Errorf("wrong password")
	}
	return nil
}
