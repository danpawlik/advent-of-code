package main

import (
	"fmt"
	"strings"
)

//var example = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
var example = "boborroboovbrvbyyvorbbbboyoobrvrovyrrvyryoyrbooyyyvbyyorvyboyovroyvoroyyoyrvbbyyvooybyrvbobrbobvbyrbbbyyyoovyrbryoyrrovbbvybbyobryovybovryobryoyryyyyyvyyyvrbbyyobvyoyvyyyvyybbrrryybrvvbyyrrrybvbybobyyryybyyyorvryobrbryvrorrovvbrorooyrroybyrbobbyrbrbbyybvobyrybyobbbryyorbyobbbbbbvorrbrrrvryvybrybbrrbbrrryoyryorrrbrvrrybrbyorrooborrryobryvybryyroyoybyyoboboryryobvyroybyvyyorryroyyyyyrobryoyvyoovroryoooyyrooobbvyrvyyborbyyyorrorbobbovbroyyyryvbryboyoyyyoovrbrrvbyyrorvrbyyyvoyybryoybbrovyryyvobybryovyrrryyvrrbryyybbyyrroyvroboybyryboyyoryyrbyvbrvbybryboryvybvyyvooyrryyyvvyrbyoyrbyobryvbyoybvbbyrrrybovbbrybrrvybvbvorrooborbbobyrryvyvbbyyvbrbrboyrovbyyrbbryobroyyyobrvyvvyovyryrbrovvyyoyybyooryvobborbvoybyybyoyovrbyryyrrobybbyooryvoyyooyoryryoyoryyyyyrrobyvyoyyorvrobyyrvyoyooyyyrvobyyvrbbovvoyrboybbyyyyrryyorobyyrbrrbbbrrbbvybovrooyryvyoryoybryvryyboovryorobrrvyboyrovbobyyrvrobryvbyryybooorryvybvybvobyrbryrryyrby"
var example_array = strings.Split(example, "")
var order = "roygbv"

func main(){
	fmt.Println("Day 02")
	fmt.Println(example)

	tmp_distance := 0
	current_distance := 0
	for _, ch := range example_array {
		// dpawlik https://pkg.go.dev/strings#Index; https://www.codecademy.com/resources/docs/go/strings/index
		target := strings.Index(order, ch)
		step := target - current_distance
		if step <= 0 {
			step = step + len(order)
		}
		tmp_distance = tmp_distance + step
		current_distance = target
	}
  fmt.Println(tmp_distance)

  // Part 2: at each move, use the remaining instruction with the biggest distance
  counts := map[string]int{}
  for _, ch := range example_array {
		counts[ch]++
  }
  tmp_distance = 0
  current_distance = 0
  for total := len(example_array); total > 0; total-- {
    best := ""
    best_step := 0
    for i := 0; i < len(order); i++ {
      ch := string(order[i])
      if counts[ch] == 0 {
				continue
      }
      s := curr_step(current_distance, i)
      if s > best_step {
				best_step = s
				best = ch
      }
    }
    counts[best]--
    tmp_distance += best_step
    current_distance = strings.Index(order, best)
  }
  fmt.Println(tmp_distance)
}


func curr_step(from int, to int) int {
       s := to - from
       if s <= 0 {
               s += len(order)
       }
       return s
}
