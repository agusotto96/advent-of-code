import Y2021.Day01Proofs

open Y2021.Day01

private def depths : List Nat :=
  [199, 200, 208, 210, 200, 207, 240, 269, 260, 263]

#guard depthIncrements depths 1 == 7
#guard depthIncrements depths 3 == 5
