func isPalindrome(s string) bool {
    clean := []rune{}
    for _, ch := range s {
        if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
            clean = append(clean, unicode.ToLower(ch))
        }
    }

    L, R := 0, len(clean)-1
    for L < R {
        if clean[L] != clean[R] {
            return false
        }
        L++
        R--
    }
    return true
}