package entity

type UserType int

const (
	GuestUser UserType = iota
	AuthorizedUser
	AdminUser
	SuperAdminUser
	SuspendedUser // user exists the user cannot be used
)

// IsValid checks if a UserType is valid
func (u UserType) IsValid() bool {
	switch u {
	case GuestUser, AuthorizedUser, AdminUser, SuperAdminUser, SuspendedUser:
		return true
	default:
		return false
	}
}

// IsAdmin checks if the user has administrative privileges
func (u UserType) IsAdmin() bool {
	switch u {
	case AdminUser, SuperAdminUser:
		return true
	default:
		return false
	}
}
