package main

import (
	"fmt"
	"strings"
)

// SplitJobCharacters memisahkan string "nama-job,nama-job" menjadi slice
func SplitJobCharacters(str string) []string {
	parts := strings.Split(str, ",")
	result := []string{}

	for _, part := range parts {
		sub := strings.Split(part, "-")
		result = append(result, sub...)
	}
	return result
}

// ReverseJobCharacters membalik string job (posisi ganjil)
func ReverseJobCharacters(arr []string) []string {
	for index, name := range arr {
		if index%2 == 1 {
			runes := []rune(name)
			for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
				runes[i], runes[j] = runes[j], runes[i]
			}
			arr[index] = string(runes)
		}
	}
	return arr
}

func decryptChar(c rune) rune {

	if c >= 'a' && c <= 'z' {
		return c - 1
	}
	return c
}

// DecryptJobCharacters menggeser setiap huruf ke huruf sebelumnya (a->z, b->a, dst)
func DecryptJobCharacters(arr []string) []string {
	// (ex: i -> h, a -> z, d -> c, o -> n, s -> r, t -> s, z -> y)
	// Your code here

	for index, name := range arr {
		if index%2 == 1 {
			decryptedChar := ""
			for _, c := range name {
				decryptedChar += string(decryptChar(c))
			}
			arr[index] = decryptedChar
		}
	}
	return arr
}

// MakingDreamTeam mengelompokkan data menjadi slice 2 dimensi
func MakingDreamTeam(arr []string) [][]string {
	// Your code here
	result := [][]string{}

	for i := 0; i < len(arr); i += 2 {
		result = append(result, []string{arr[i], arr[i+1]})
	}

	return result
}

// StartUpMatchMaking fungsi utama yang menggabungkan semua proses
func StartUpMatchMaking(str string) string {
	// Your code here
	splited := SplitJobCharacters(str)
	reversed := ReverseJobCharacters(splited)
	decrypted := DecryptJobCharacters(reversed)
	teams := MakingDreamTeam(decrypted)

	if len(teams) < 3 {
		return "Minimum 3 members in the team"
	}

	hipster := false
	hacker := false
	hustler := false

	for _, team := range teams {
		switch team[1] {
		case "hustler":
			hustler = true
		case "hipster":
			hipster = true
		case "hacker":
			hacker = true
		}

	}

	if !hipster || !hacker || !hustler {
		return "The job composition in the team is not suitable"
	}

	return "Match your Dream Start-Up Team"
}

// --- CONTOH PEMANGGILAN ---
func main() {

	fmt.Println(StartUpMatchMaking("idaz-sfmutvi,anggara-sfutqji,fika-sfldbi"))
	// Match your Dream Start-Up Team

	fmt.Println(StartUpMatchMaking("eko-sfldbi,fajrin-sfmutvi,abdullah-sfutqji,anggara-sfutqji"))
	// Match your Dream Start-Up Team

	fmt.Println(StartUpMatchMaking("abdullah-sfldbi,fajrin-sfmutvi,samir-sfldbi,eko-sfmutvi,basil-sfmutvi"))
	// The job composition in the team is not suitable

	fmt.Println(StartUpMatchMaking("samir-sfmutvi,basil-sfutqji,eko-sfmutvi"))
	// The job composition in the team is not suitable

	fmt.Println(StartUpMatchMaking("samir-sfmutvi,basil-sfutqji"))
	// Minimum 3 members in the team
}
