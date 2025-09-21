package response

// UserResponse response untuk user data
type UserResponse struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Photo    string `json:"photo"`
	RoleName string `json:"role_name"`
}

// PaginationResponse response untuk pagination
type PaginationResponse struct {
	CurrentPage  int   `json:"current_page"`
	TotalPages   int   `json:"total_pages"`
	TotalRecords int64 `json:"total_records"`
	Limit        int   `json:"limit"`
	HasNext      bool  `json:"has_next"`
	HasPrev      bool  `json:"has_prev"`
}

// GetAllUsersResponse response untuk GetAllUsers dengan pagination
type GetAllUsersResponse struct {
	Users      []UserResponse     `json:"users"`
	Pagination PaginationResponse `json:"pagination"`
}

// UserRoleResponse response untuk UserRole
type UserRoleResponse struct {
	ID     uint         `json:"id"`
	UserID uint         `json:"user_id"`
	RoleID uint         `json:"role_id"`
	User   UserResponse `json:"user"`
	Role   RoleResponse `json:"role"`
}

// GetAllUserRolesResponse response untuk GetAllUserRoles dengan pagination
type GetAllUserRolesResponse struct {
	UserRoles  []UserRoleResponse `json:"user_roles"`
	Pagination PaginationResponse `json:"pagination"`
}
