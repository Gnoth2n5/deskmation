package lifecycle

const AppName = "Deskmation"

// IsAutoStartEnabled kiểm tra xem ứng dụng có được thiết lập tự khởi động cùng OS không
func IsAutoStartEnabled() bool {
	return isAutoStartEnabled()
}

// SetAutoStart bật hoặc tắt chế độ tự khởi động cùng OS
func SetAutoStart(enable bool) error {
	return setAutoStart(enable)
}
