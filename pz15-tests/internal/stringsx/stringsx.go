package stringsx

// Clip ограничивает длину в байтах; в задании допустимо не обрабатывать UTF-8.
func Clip(s string, max int) string {
    if max < 0 { max=0 }; if len(s)<=max { return s }; return s[:max]
}
