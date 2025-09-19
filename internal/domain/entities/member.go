package entities

import (
	"errors"
	"time"
)

type Member struct {
	ID         MemberID
	FirstName  string
	MiddleName *string
	LastName   string
	Nickname   string
	Email      Email
	Avatar     *string
	Roles      []Role
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type MemberID uint
type Email string

// Domain Method
func (m *Member) GetFullName() string {
	if m.MiddleName != nil {
		return m.FirstName + " " + *m.MiddleName + " " + m.LastName
	}

	return m.FirstName + " " + m.LastName
}

func (m *Member) HasRole(roleName string) bool {
	for _, role := range m.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

func (m *Member) ValidateEmail() error {
	if len(string(m.Email)) == 0 {
		return errors.New("email is required")
	}
	return nil
}

type Role struct {
	ID 	 uint
	Name string
}

func NewMember(firstName, lastName, nickname string, email Email) (*Member, error) {
	member := &Member{
		FirstName: firstName,
		LastName: lastName,
		Nickname: nickname,
		Email: email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := member.ValidateEmail(); err != nil {
		return nil, err
	}

	if len(firstName) == 0 || len(lastName) == 0 {
		return nil, errors.New("first name and last name are required")
	}

	return member, nil
}