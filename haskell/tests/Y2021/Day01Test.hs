module Y2021.Day01Test (tests) where

import Test.HUnit
import Y2021.Day01 (readDepths, depthIncrements)

tests :: Test
tests = TestList
    [ TestLabel "example part 1" $ TestCase $
        assertEqual "depth increments" 7 (depthIncrements example 1)
    , TestLabel "example part 2" $ TestCase $
        assertEqual "depth increments" 5 (depthIncrements example 3)
    , TestLabel "input part 1" $ TestCase $ do
        depths <- readDepths "../inputs/202101.txt"
        assertEqual "depth increments" 1655 (depthIncrements depths 1)
    , TestLabel "input part 2" $ TestCase $ do
        depths <- readDepths "../inputs/202101.txt"
        assertEqual "depth increments" 1683 (depthIncrements depths 3)
    ]
  where
    example = [199, 200, 208, 210, 200, 207, 240, 269, 260, 263]
