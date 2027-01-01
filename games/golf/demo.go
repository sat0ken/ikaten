package golf

// demoShots are the demo's shots for each hole, as an angle and a power,
// found on a PC by search (see TestDemo). The physics is in fixed point,
// so they play the same on every machine.
var demoShots = [holeCount][][2]int{
	{[2]int{8, 56}},                                     // 1
	{[2]int{740, 84}},                                   // 2
	{[2]int{800, 68}, [2]int{0, 20}},                    // 3
	{[2]int{1008, 96}, [2]int{32, 56}},                  // 4
	{[2]int{152, 96}},                                   // 5
	{[2]int{456, 92}},                                   // 6
	{[2]int{592, 92}, [2]int{932, 96}, [2]int{320, 76}}, // 7
	{[2]int{92, 72}, [2]int{232, 76}},                   // 8
	{[2]int{492, 96}, [2]int{972, 96}, [2]int{4, 76}},   // 9
}
