package dto

type UserInfo struct {
	UserID       int    `json:"user_id"`
	Email        string `json:"email"`
	FullName     string `json:"full_name"`
	JwtToken     string `json:"jwt_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

// ตัวอย่างฟังก์ชันแต่งเติมข้อมูลเพิ่มเติมใน DTO
func (u *UserInfo) SetFullName(firstname, lastname string) {
	u.FullName = firstname + " " + lastname
}
