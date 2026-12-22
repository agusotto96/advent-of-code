import Y2021.Day01

open Y2021.Day01

private def depths : List Nat :=
  [199, 200, 208, 210, 200, 207, 240, 269, 260, 263]

#guard depthIncrements depths 1 == 7
#guard depthIncrements depths 3 == 5

#guard depthIncrements [] 1 == 0
#guard depthIncrements [199] 1 == 0
#guard depthIncrements depths 0 == 0
#guard depthIncrements depths 10 == 0
#guard depthIncrements depths 11 == 0
