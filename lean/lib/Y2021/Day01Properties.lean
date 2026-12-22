namespace Y2021.Day01

abbrev Report := List Nat
abbrev Solution := Report → Nat → Nat

/-- A zero-sized window cannot produce increases. -/
def ZeroWindow (solve : Solution) : Prop :=
  ∀ xs, solve xs 0 = 0

/-- Increases cannot exceed the number of consecutive window comparisons. -/
def Bounded (solve : Solution) : Prop :=
  ∀ xs k, solve xs k ≤ xs.length - k

/-- Without two complete consecutive windows, there are no increases. -/
def OversizedWindow (solve : Solution) : Prop :=
  ∀ xs k, xs.length ≤ k → solve xs k = 0

/-- Equal measurements cannot produce increases, regardless of window size. -/
def ConstantDepths (solve : Solution) : Prop :=
  ∀ depth count k, solve (List.replicate count depth) k = 0

/-- Adding the same constant to every measurement preserves the count. -/
def TranslationInvariant (solve : Solution) : Prop :=
  ∀ xs k c, solve (xs.map (· + c)) k = solve xs k

/-- Multiplying every measurement by the same positive constant preserves the count. -/
def PositiveScalingInvariant (solve : Solution) : Prop :=
  ∀ xs k c, c > 0 → solve (xs.map (· * c)) k = solve xs k

/-- Appending measurements cannot decrease the number of increases. -/
def AppendMonotonicity (solve : Solution) : Prop :=
  ∀ xs ys k, solve xs k ≤ solve (xs ++ ys) k

/-- A non-exhaustive set of behavioral guarantees, independent of any implementation.
    These properties do not constitute a complete specification of the problem. -/
def Properties (solve : Solution) : Prop :=
  ZeroWindow solve ∧
  Bounded solve ∧
  OversizedWindow solve ∧
  ConstantDepths solve ∧
  TranslationInvariant solve ∧
  PositiveScalingInvariant solve ∧
  AppendMonotonicity solve

theorem boundedImpliesOversized (solve : Solution) (bound : Bounded solve) :
    OversizedWindow solve := by
  intro xs k h
  have limit := bound xs k
  omega

end Y2021.Day01
