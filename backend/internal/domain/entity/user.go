package entity

type User struct {
	ID       int    // 业务唯一标识
	Username string // 用户名
	Password string // 密码
	Email    string // 邮箱
	IsGuest  bool   // 是否为访客账号
}
