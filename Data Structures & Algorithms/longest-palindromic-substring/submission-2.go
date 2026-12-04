func longestPalindrome(s string) string {
	l,r := 0,0
    for i := range s {
		a,b := grow_palindrome(i,i,s)
		c,d := grow_palindrome(i,i+1,s)
		if b-a > r-l {
			r = b
			l = a
		}
		if d-c > r-l {
			r = d
			l = c
		}
	}
	return s[l:r+1]
}

func grow_palindrome(l,r int, s string) (int,int) {
	for l >= 0 && r < len(s) {
		if s[l] != s[r] { break }
		l --
		r ++
	}
	return l+1,r-1
}
