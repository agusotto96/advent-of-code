namespace Y2021.Day01

/-- Counts increases between consecutive window sums. -/
def depthIncrements (depths : List Nat) (windowSize : Nat) : Nat :=
  let pairs := depths.zip (depths.drop windowSize)
  let increments := pairs.filter (fun (first, second) => first < second)
  increments.length

end Y2021.Day01
