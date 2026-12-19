module Y2021.Day01 (readDepths, depthIncrements) where

import Data.List (tails)
import Data.Function ((&))

readDepths :: FilePath -> IO [Int]
readDepths file = do
    content <- readFile file
    return (map read (lines content))

depthIncrements :: [Int] -> Int -> Int
depthIncrements depths windowSize =
    depths
        & tails
        & map (take windowSize)
        & takeWhile ((== windowSize) . length)
        & map sum
        & (\values -> zip values (drop 1 values))
        & filter (uncurry (<))
        & length
