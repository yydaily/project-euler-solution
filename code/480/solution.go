package main

import "fmt"

const phrase = "thereisasyetinsufficientdataforameaningfulanswer"
const limit = 15

func letters() [26]int {
	var freq [26]int
	for _, c := range phrase {
		freq[c-'a']++
	}
	return freq
}

func count(freq [26]int, slots int) int64 {
	// Include the empty suffix, since the prefix itself comes first.
	var ways [limit + 1]int64
	ways[0] = 1
	for _, copies := range freq {
		for length := slots; length >= 1; length-- {
			choose := int64(1)
			for k := 1; k <= copies && k <= length; k++ {
				choose = choose * int64(length-k+1) / int64(k)
				ways[length] += ways[length-k] * choose
			}
		}
	}
	var total int64
	for _, v := range ways {
		total += v
	}
	return total
}

func rankOf(word string) int64 {
	freq := letters()
	var pos int64
	for j, ch := range word {
		for i := 0; i < int(ch-'a'); i++ {
			if freq[i] == 0 {
				continue
			}
			freq[i]--
			pos += count(freq, limit-j-1)
			freq[i]++
		}
		freq[ch-'a']--
		pos++
	}
	return pos
}

func unrank(pos int64) string {
	freq := letters()
	var word []byte
	for slots := limit - 1; slots >= 0; slots-- {
		for i := 0; i < 26; i++ {
			if freq[i] == 0 {
				continue
			}
			freq[i]--
			size := count(freq, slots)
			if pos <= size {
				word = append(word, byte('a'+i))
				pos--
				if pos == 0 {
					return string(word)
				}
				break
			}
			pos -= size
			freq[i]++
		}
	}
	panic("position out of range")
}

func main() {
	target := rankOf("legionary") + rankOf("calorimeters") - rankOf("annihilate") +
		rankOf("orchestrated") - rankOf("fluttering")
	fmt.Println(unrank(target))
}
