module Main where

import qualified System.Exit as Exit
import Test.HUnit
import qualified Y2021.Day01Test as Day01

main :: IO ()
main = do
    result <- runTestTT Day01.tests
    if failures result > 0 || errors result > 0 then Exit.exitFailure else Exit.exitSuccess
