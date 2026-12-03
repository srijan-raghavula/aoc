package main

import (
	"fmt"
	"strconv"
)

func runSolution(input []string) int {
	fmt.Println("getting frequency map")
	freqMap := getFreq(input)
	fmt.Println("getting podium keys")
	podiumKeys := getSmallestPodiumKeys(freqMap)
	return multiplyKeys(podiumKeys)
}

func multiplyKeys(keys [3]string) int {
	product := 1
	fmt.Println("keys: ")
	for _, key := range keys {
		num, err := strconv.Atoi(key)
		fmt.Println(key)
		checkErr(err)
		product *= num
	}
	return product
}

func getSmallestPodiumKeys(freqMap map[string]int) [3]string {
	firstMax := "272"
	secondMax := "533"
	thirdMax := "271"
	for key, val := range freqMap {
		fmt.Println("key	val	firstMax	secondMax	thirdMax")
		fmt.Printf("%v	%v	%v		%v		%v\n", key, val, firstMax, secondMax, thirdMax)
		if val < freqMap[firstMax] {
			thirdMax = secondMax
			secondMax = firstMax
			firstMax = key
		} else if val == freqMap[firstMax] || (val > freqMap[firstMax] && val < freqMap[secondMax]) {
			thirdMax = secondMax
			secondMax = key
		} else if val == freqMap[secondMax] || (val > freqMap[secondMax] && val < freqMap[thirdMax]) {
			thirdMax = key
		}
		fmt.Println("key	val	firstMax	secondMax	thirdMax")
		fmt.Printf("%v	%v	%v		%v		%v\n", key, val, firstMax, secondMax, thirdMax)
	}
	for key, val := range freqMap {
		fmt.Printf("ID: %s, Frequency: %d\n", key, val)
	}
	return [3]string{firstMax, secondMax, thirdMax}
}

func getFreq(input []string) map[string]int {
	freq := make(map[string]int)
	for _, value := range input {
		freq[value]++
	}
	delete(freq, "")
	return freq
}
