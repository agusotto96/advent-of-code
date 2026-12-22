import Y2021.Day01

open Y2021.Day01

private def depths : List Nat :=
  [199, 200, 208, 210, 200, 207, 240, 269, 260, 263]

#guard depthIncrements depths 1 == 7
#guard depthIncrements depths 3 == 5

-- A zero-sized window yields no increments for any list of depths.
theorem zeroWindow (depths : List Nat) : depthIncrements depths 0 = 0 := by
  induction depths with
  | nil => simp [depthIncrements]
  | cons first rest ih => simp_all [depthIncrements]

-- The number of increases cannot exceed the number of comparisons.
theorem incrementsBound (depths : List Nat) (windowSize : Nat) :
    depthIncrements depths windowSize ≤ depths.length - windowSize := by
  unfold depthIncrements
  apply Nat.le_trans (List.length_filter_le _ _)
  simp only [List.length_zip, List.length_drop]
  omega

-- Without two complete windows, there are no increases to count.
theorem oversizedWindow (depths : List Nat) (windowSize : Nat)
    (h : depths.length ≤ windowSize) : depthIncrements depths windowSize = 0 := by
  have bound := incrementsBound depths windowSize
  omega

-- Equal measurements yield no increases, regardless of the window size.
theorem constantDepths (depth count windowSize : Nat) :
    depthIncrements (List.replicate count depth) windowSize = 0 := by
  simp [depthIncrements]
