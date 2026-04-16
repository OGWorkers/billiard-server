package domain_dto

import "time"

type UserUpdatePatch struct {
	FirstName  *string
	LastName   *string
	MiddleName *string
	PhotoURL   *string
	BirthDate  *time.Time
	Email      *string
	Phone      *string
	Gender     *string
	Country    *string
	City       *string
}
