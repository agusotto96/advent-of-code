import Y2021.Day01
import Y2021.Day01Properties

namespace Y2021.Day01

theorem zeroWindow : ZeroWindow depthIncrements := by
  intro depths
  induction depths with
  | nil => simp [depthIncrements]
  | cons first rest ih => simp_all [depthIncrements]

theorem incrementsBound : Bounded depthIncrements := by
  intro depths windowSize
  unfold depthIncrements
  apply Nat.le_trans (List.length_filter_le _ _)
  simp only [List.length_zip, List.length_drop]
  omega

theorem oversizedWindow : OversizedWindow depthIncrements :=
  boundedImpliesOversized depthIncrements incrementsBound

theorem constantDepths : ConstantDepths depthIncrements := by
  intro depth count windowSize
  simp [depthIncrements]

theorem translationInvariant : TranslationInvariant depthIncrements := by
  intro depths windowSize constant
  simp [depthIncrements, ← List.map_drop, List.zip_map, List.filter_map, Function.comp_def]

theorem positiveScalingInvariant : PositiveScalingInvariant depthIncrements := by
  intro depths windowSize factor positive
  simp [depthIncrements, ← List.map_drop, List.zip_map, List.filter_map,
    Function.comp_def, Nat.mul_lt_mul_right positive]

theorem appendMonotonicity : AppendMonotonicity depthIncrements := by
  intro depths extra windowSize
  have zipPrefix (as bs cs ds : List Nat) :
      as.zip bs <+: (as ++ cs).zip (bs ++ ds) := by
    induction as generalizing bs with
    | nil => simp
    | cons a as ih =>
      cases bs with
      | nil => simp
      | cons b bs => simpa using ih bs
  unfold depthIncrements
  rw [List.drop_append]
  exact ((zipPrefix depths (depths.drop windowSize) extra
    (extra.drop (windowSize - depths.length))).filter _).length_le

theorem depthIncrementsProperties : Properties depthIncrements :=
  ⟨zeroWindow, incrementsBound, oversizedWindow, constantDepths,
    translationInvariant, positiveScalingInvariant, appendMonotonicity⟩

end Y2021.Day01
